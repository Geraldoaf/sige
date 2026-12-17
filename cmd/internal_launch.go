package cmd

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"syscall"

	"sige/internal/sandbox"
)

type internalLaunchOptions struct {
	syncFd            int
	rootfs            string
	workspace         string
	tmpLimitMB        int
	fileLimitMB       int
	nofileLimit       int
	workspaceWritable bool
	enableAsan        bool
	allowLsanPtrace   bool
}

func newInternalLaunchFlagSet(name string, opts *internalLaunchOptions, includeSyncFd bool) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	if includeSyncFd {
		fs.IntVar(&opts.syncFd, "sync-fd", -1, "File descriptor for synchronization")
	}
	fs.StringVar(&opts.rootfs, "rootfs", "", "Temporary rootfs path for the sandbox")
	fs.StringVar(&opts.workspace, "workspace", "", "Working directory to mount in the sandbox")
	fs.IntVar(&opts.tmpLimitMB, "tmp-limit", 64, "Size limit for /tmp in MB")
	fs.IntVar(&opts.fileLimitMB, "file-limit", 15, "Maximum file size limit in MB")
	fs.IntVar(&opts.nofileLimit, "nofile-limit", 256, "Maximum open files/sockets limit")
	fs.BoolVar(&opts.workspaceWritable, "workspace-writable", false, "Mount /workspace as read-write (compilation only)")
	fs.BoolVar(&opts.enableAsan, "asan", false, "Inject ASAN_OPTIONS=detect_leaks=0 into child environment")
	fs.BoolVar(&opts.allowLsanPtrace, "allow-lsan-ptrace", false, "Allow LSan ptrace inspection rules in seccomp")
	return fs
}

// runInternalLaunch sincroniza com o cgroup do daemon e inicia o processo filho nos novos namespaces.
func runInternalLaunch(rawArgs []string) error {
	var opts internalLaunchOptions
	fs := newInternalLaunchFlagSet("internal-launch", &opts, true)
	if err := fs.Parse(rawArgs); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	args := fs.Args()
	if len(args) < 1 {
		return fmt.Errorf("requires at least 1 arg(s), only received 0")
	}

	syncFd := opts.syncFd
	rootfs := opts.rootfs
	workspace := opts.workspace
	tmpLimitMB := opts.tmpLimitMB
	fileLimitMB := opts.fileLimitMB
	nofileLimit := opts.nofileLimit
	workspaceWritable := opts.workspaceWritable
	enableAsan := opts.enableAsan
	allowLsanPtrace := opts.allowLsanPtrace

	if syncFd != -1 {
		f := os.NewFile(uintptr(syncFd), "sync-pipe")
		if f != nil {
			buf := make([]byte, 1)
			n, readErr := f.Read(buf)
			f.Close()
			if n != 1 || readErr != nil || buf[0] != 1 {
				fmt.Fprintln(os.Stderr, "Error: sync-pipe closed without parent authorization token; aborting fail-closed.")
				os.Exit(1)
			}
		}
	}

	self, err := os.Executable()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error obtaining executable path: %v\n", err)
		os.Exit(1)
	}

	// Cria processo filho nos novos namespaces (PID, UTS, NET, NS, IPC)
	childArgs := []string{
		"internal-launch-ns-child",
		"--rootfs", rootfs,
		"--workspace", workspace,
		"--tmp-limit", fmt.Sprintf("%d", tmpLimitMB),
		"--file-limit", fmt.Sprintf("%d", fileLimitMB),
		"--nofile-limit", fmt.Sprintf("%d", nofileLimit),
	}
	if workspaceWritable {
		childArgs = append(childArgs, "--workspace-writable")
	}
	if enableAsan {
		childArgs = append(childArgs, "--asan")
	}
	if allowLsanPtrace {
		childArgs = append(childArgs, "--allow-lsan-ptrace")
	}
	childArgs = append(childArgs, "--")
	childArgs = append(childArgs, args...)

	child := exec.Command(self, childArgs...)
	child.Stdin = os.Stdin
	child.Stdout = os.Stdout
	child.Stderr = os.Stderr
	child.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: syscall.CLONE_NEWPID | syscall.CLONE_NEWUTS | syscall.CLONE_NEWNET |
			syscall.CLONE_NEWNS | syscall.CLONE_NEWIPC,
	}

	if err := child.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			if ws, ok := exitErr.Sys().(syscall.WaitStatus); ok {
				if ws.Signaled() {
					sig := ws.Signal()
					os.Exit(128 + int(sig))
				}
			}
			os.Exit(exitErr.ExitCode())
		}
		fmt.Fprintf(os.Stderr, "Error executing PID namespace child process: %v\n", err)
		os.Exit(1)
	}
	os.Exit(0)
	return nil
}

// runInternalLaunchNSChild isola o sistema de arquivos (pivot_root), aplica seccomp e executa o comando do usuário.
func runInternalLaunchNSChild(rawArgs []string) error {
	var opts internalLaunchOptions
	fs := newInternalLaunchFlagSet("internal-launch-ns-child", &opts, false)
	if err := fs.Parse(rawArgs); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	args := fs.Args()
	if len(args) < 1 {
		return fmt.Errorf("requires at least 1 arg(s), only received 0")
	}

	rootfs := opts.rootfs
	workspace := opts.workspace
	tmpLimitMB := opts.tmpLimitMB
	fileLimitMB := opts.fileLimitMB
	nofileLimit := opts.nofileLimit
	workspaceWritable := opts.workspaceWritable
	enableAsan := opts.enableAsan
	allowLsanPtrace := opts.allowLsanPtrace

	// Trava a goroutine na thread do SO para que alterações de capabilities,
	// bounding set e credenciais não se percam em trocas de thread do runtime Go.
	runtime.LockOSThread()
	traceEnabled := sandbox.TracePhasesEnabled()
	var tNsStart int64
	if traceEnabled {
		tNsStart = sandbox.MonoNowNs()
	}

	// Fail-closed: antes, argumentos vazios faziam este bloco ser PULADO e
	// o comando do usuário rodava mesmo assim — sem pivot_root, sem
	// rlimits, sem esvaziar o bounding set e sem rebaixar para nobody.
	// Isolamento não pode ser opcional: sem os caminhos, aborta.
	if rootfs == "" || workspace == "" {
		fmt.Fprintln(os.Stderr, "Error: --rootfs and --workspace are required; refusing to execute without isolation.")
		os.Exit(1)
	}

	if err := sandbox.ConfigureSandboxNamespace(rootfs, workspace, tmpLimitMB, fileLimitMB, nofileLimit, workspaceWritable); err != nil {
		fmt.Fprintf(os.Stderr, "Error configuring sandbox namespaces: %v\n", err)
		os.Exit(1)
	}

	targetCmd := args[0]
	targetArgs := args[1:]

	path, err := exec.LookPath(targetCmd)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Command not found in sandbox: %v\n", err)
		os.Exit(1)
	}

	if err := sandbox.ApplySeccompFilter(allowLsanPtrace); err != nil {
		fmt.Fprintf(os.Stderr, "Error applying seccomp filter: %v\n", err)
		os.Exit(1)
	}
	var tSeccompDone int64
	if traceEnabled {
		tSeccompDone = sandbox.MonoNowNs()
	}

	cleanEnv := []string{
		"PATH=/usr/local/bin:/usr/bin:/bin",
		"HOME=/tmp",
		"LANG=C.UTF-8",
		"TERM=xterm-256color",
	}
	if enableAsan {
		cleanEnv = append(cleanEnv, "ASAN_OPTIONS=detect_leaks=0")
	}
	// Inicia o processo do usuário como processo filho (PID > 1 no namespace).
	// O processo atual (PID 1 do namespace) atua como mini-init para colher zumbis
	// e repassar sinais ao processo do usuário, garantindo semântica POSIX padrão.
	userCmd := exec.Command(path, targetArgs...)
	userCmd.Stdin = os.Stdin
	userCmd.Stdout = os.Stdout
	userCmd.Stderr = os.Stderr
	userCmd.Env = cleanEnv

	sigChan := make(chan os.Signal, 8)
	signal.Notify(sigChan, syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP)

	var tUserStart int64
	if traceEnabled {
		tUserStart = sandbox.MonoNowNs()
	}
	if err := userCmd.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Error starting user process: %v\n", err)
		os.Exit(1)
	}

	go func() {
		for sig := range sigChan {
			if userCmd.Process != nil {
				_ = userCmd.Process.Signal(sig)
			}
		}
	}()

	waitErr := userCmd.Wait()

	// Como PID 1 do namespace, colhe quaisquer outros processos filhos órfãos
	for {
		var ws syscall.WaitStatus
		p, _ := syscall.Wait4(-1, &ws, syscall.WNOHANG, nil)
		if p <= 0 {
			break
		}
	}

	if traceEnabled {
		tUserEnd := sandbox.MonoNowNs()
		fmt.Fprintf(os.Stderr, "\nSIGE_TRACE %d %d %d %d %d\n", tNsStart, sandbox.LastVfsDoneNs, tSeccompDone, tUserStart, tUserEnd)
	}

	if waitErr != nil {
		if exitErr, ok := waitErr.(*exec.ExitError); ok {
			if ws, ok := exitErr.Sys().(syscall.WaitStatus); ok {
				if ws.Signaled() {
					sig := ws.Signal()
					os.Exit(128 + int(sig))
				}
			}
			os.Exit(exitErr.ExitCode())
		}
		os.Exit(1)
	}
	os.Exit(0)
	return nil
}
