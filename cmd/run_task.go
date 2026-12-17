package cmd

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"sige/internal/config"
	"sige/internal/sandbox"
	"strings"
	"time"
)

type runTaskOptions struct {
	memLimit        int64
	cpuLimit        string
	taskName        string
	timeoutSec      int
	tmpLimit        int
	fileLimitFlag   int
	nofileLimitFlag int
}

func newRunTaskFlagSet(opts *runTaskOptions) *flag.FlagSet {
	fs := flag.NewFlagSet("run-task", flag.ContinueOnError)
	fs.Int64Var(&opts.memLimit, "mem", 50, "Memory limit in MB")
	fs.Int64Var(&opts.memLimit, "m", 50, "Memory limit in MB (shorthand)")
	fs.StringVar(&opts.cpuLimit, "cpu", "", "CPU limit in % (e.g. '10') or in cgroup format (e.g. '10000 100000')")
	fs.StringVar(&opts.cpuLimit, "c", "", "CPU limit (shorthand)")
	fs.StringVar(&opts.taskName, "name", "sige-sandbox", "Sandbox name (cgroup slice)")
	fs.StringVar(&opts.taskName, "n", "sige-sandbox", "Sandbox name (shorthand)")
	fs.IntVar(&opts.timeoutSec, "timeout", 0, "Time limit in seconds (0 = unlimited)")
	fs.IntVar(&opts.timeoutSec, "t", 0, "Time limit in seconds (shorthand)")
	fs.IntVar(&opts.tmpLimit, "tmp-limit", 64, "Size limit for /tmp in MB (0 = read-only)")
	fs.IntVar(&opts.fileLimitFlag, "file-limit", 15, "Maximum file size limit in MB (0 = unlimited)")
	fs.IntVar(&opts.nofileLimitFlag, "nofile-limit", 256, "Maximum open files/sockets limit (0 = unlimited)")
	return fs
}

func runTask(rawArgs []string) error {
	var opts runTaskOptions
	fs := newRunTaskFlagSet(&opts)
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

	changed := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) {
		changed[f.Name] = true
	})

	defaultCfg, err := config.Resolve("config.json")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Configuration error: %v\n", err)
		os.Exit(1)
	}

	bootstrapPrivileged()

	custom := config.CustomLimits{}
	if changed["mem"] || changed["m"] {
		custom.MemoryMB = opts.memLimit
	}
	if changed["cpu"] || changed["c"] {
		custom.CPU = opts.cpuLimit
	}
	if changed["timeout"] || changed["t"] {
		custom.TimeoutSec = opts.timeoutSec
	}
	if changed["tmp-limit"] {
		custom.TmpLimitMB = opts.tmpLimit
	}
	if changed["file-limit"] {
		custom.MaxFileSizeMB = opts.fileLimitFlag
	}
	if changed["nofile-limit"] {
		custom.MaxOpenFiles = opts.nofileLimitFlag
	}

	resolved := config.MergeLimits(defaultCfg, custom)

	resolvedName := opts.taskName
	if !changed["name"] && !changed["n"] {
		resolvedName = fmt.Sprintf("sandbox-%d", time.Now().UnixNano())
	}

	sandboxConfig := sandbox.Config{
		Name:          resolvedName,
		MemoryMB:      resolved.MemoryMB,
		CPU:           resolved.CPU,
		TimeoutSec:    resolved.TimeoutSec,
		TmpLimitMB:    resolved.TmpLimitMB,
		MaxFileSizeMB: resolved.MaxFileSizeMB,
		MaxOpenFiles:  resolved.MaxOpenFiles,
	}

	memStr := fmt.Sprintf("%dMB", sandboxConfig.MemoryMB)
	if sandboxConfig.MemoryMB <= 0 {
		memStr = "unlimited"
	}

	cpuStr := sandboxConfig.CPU
	if cpuStr == "" {
		cpuStr = "unlimited"
	}

	tmpStr := fmt.Sprintf("%dMB", sandboxConfig.TmpLimitMB)
	if sandboxConfig.TmpLimitMB <= 0 {
		tmpStr = "read-only"
	}

	fileStr := fmt.Sprintf("%dMB", sandboxConfig.MaxFileSizeMB)
	if sandboxConfig.MaxFileSizeMB <= 0 {
		fileStr = "unlimited"
	}

	fmt.Printf("Starting sandbox '%s' (%s RAM, CPU: %s, Timeout: %ds, /tmp: %s, FileLimit: %s, OpenFiles: %d)...\n",
		sandboxConfig.Name, memStr, cpuStr, sandboxConfig.TimeoutSec, tmpStr, fileStr, sandboxConfig.MaxOpenFiles)

	taskCmd := args[0]
	taskArgs := args[1:]

	fmt.Printf("Executing: %s %s\n", taskCmd, strings.Join(taskArgs, " "))

	result, err := sandbox.Execute(sandboxConfig, taskCmd, taskArgs)

	memPeakStr := config.FormatBytes(result.MemoryPeak)

	fmt.Printf("\n--- Sandbox Execution Summary ---\n")
	fmt.Printf("Termination Status: %s\n", strings.ToUpper(result.Status))
	fmt.Printf("Exit Code         : %d\n", result.ExitCode)

	durationLimit := "unlimited"
	if result.LimitTimeoutSec > 0 {
		durationLimit = fmt.Sprintf("%ds", result.LimitTimeoutSec)
	}
	fmt.Printf("Elapsed Time      : %v (Limit: %s)\n", result.Duration.Round(time.Millisecond), durationLimit)
	fmt.Printf("CPU Time          : User: %v, Sys: %v\n", result.CPUUserTime.Round(time.Microsecond), result.CPUSystemTime.Round(time.Microsecond))

	memoryLimit := "unlimited"
	if result.LimitMemoryBytes > 0 {
		memoryLimit = config.FormatBytes(result.LimitMemoryBytes)
	}
	fmt.Printf("Peak RAM Usage    : %s (Limit: %s)\n", memPeakStr, memoryLimit)

	fileSizeLimit := "unlimited"
	if result.LimitFileSizeMax > 0 {
		fileSizeLimit = config.FormatBytes(result.LimitFileSizeMax)
	}
	fmt.Printf("File Size Limit   : %s\n", fileSizeLimit)
	fmt.Printf("Open Files Limit  : %d descriptors\n", result.LimitOpenFiles)
	fmt.Printf("----------------------------------\n")

	if result.Stderr != "" {
		fmt.Printf("\n--- Standard Error (Stderr) ---\n%s---------------------------------\n", result.Stderr)
	}
	if result.Stdout != "" {
		fmt.Printf("\n--- Standard Output (Stdout) ---\n%s---------------------------------\n", result.Stdout)
	}

	if err != nil {
		fmt.Printf("\nProcess Error: %v\n", err)
		if result.Status == "oom" {
			fmt.Println("Hint: The process was killed due to memory exhaustion (Out-Of-Memory Killer).")
		} else if result.Status == "timeout" {
			fmt.Println("Hint: The process was killed because it exceeded the timeout limit.")
		} else if result.Status == "file_size_exceeded" {
			fmt.Println("Hint: The process was killed because it attempted to write a file exceeding the maximum size limit.")
		}
	}
	return nil
}
