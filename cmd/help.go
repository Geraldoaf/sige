package cmd

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"sige/internal/cgroups"
	"sige/internal/cli"
)

func newRootFlagSet(cliInput *string) *flag.FlagSet {
	fs := flag.NewFlagSet("sige", flag.ContinueOnError)
	fs.StringVar(cliInput, "input", "", "CLI terminal mode command input")
	fs.StringVar(cliInput, "i", "", "CLI terminal mode command input (shorthand)")
	fs.Usage = printRootHelp
	return fs
}

func printRootHelp() {
	fmt.Println(`SIGE - Execution Isolation and Management System
SIGE: Secure sandbox for executing untrusted code via cgroups v2, namespaces, and seccomp.

Usage:
  sige [command]
  sige [-i | --input] <command>

Available Commands:
  api              Starts the HTTP API server
  cgroups-version  Verifies system cgroups version
  run-task         Runs an isolated command inside a cgroup v2 sandbox

Flags:
  -i, --input string   CLI terminal mode command input
  -h, --help           Help for sige`)
}

// Execute inicializa a delegação do cgroups quando necessário e executa a linha de comando raiz.
func Execute() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "internal-launch-ns-child", "help", "-h", "--help":
		default:
			cgroups.SetupDelegation()
		}
	}

	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "Error executing command: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		printRootHelp()
		return nil
	}

	switch args[0] {
	case "api":
		return runAPI(args[1:])
	case "cgroups-version":
		return runVerifyCgroups(args[1:])
	case "run-task":
		return runTask(args[1:])
	case "internal-launch":
		return runInternalLaunch(args[1:])
	case "internal-launch-ns-child":
		return runInternalLaunchNSChild(args[1:])
	case "-h", "--help", "help":
		printRootHelp()
		return nil
	default:
		var cliInput string
		fs := newRootFlagSet(&cliInput)
		if err := fs.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return nil
			}
			return err
		}
		if len(fs.Args()) > 0 {
			return fmt.Errorf("unknown command %q", fs.Args()[0])
		}
		if cliInput != "" {
			cli.Run(cliInput)
		} else {
			printRootHelp()
		}
		return nil
	}
}
