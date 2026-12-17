package cmd

import (
	"testing"
)

func TestCLIVerifyCgroups(t *testing.T) {
	if err := runVerifyCgroups(nil); err != nil {
		t.Fatalf("runVerifyCgroups falhou: %v", err)
	}
}

func TestCLIRootCmdFlags(t *testing.T) {
	var cliInput string
	fs := newRootFlagSet(&cliInput)
	for _, name := range []string{"input", "i"} {
		if fs.Lookup(name) == nil {
			t.Errorf("Flag %q não encontrada no comando raiz", name)
		}
	}
}

func TestCLIRunTaskFlags(t *testing.T) {
	var opts runTaskOptions
	fs := newRunTaskFlagSet(&opts)

	expected := []string{
		"mem", "m",
		"cpu", "c",
		"name", "n",
		"timeout", "t",
		"tmp-limit",
		"file-limit",
		"nofile-limit",
	}
	for _, name := range expected {
		if fs.Lookup(name) == nil {
			t.Errorf("Flag %q não encontrada no comando run-task", name)
		}
	}
}

func TestCLIInternalLaunchFlags(t *testing.T) {
	var opts internalLaunchOptions
	fs := newInternalLaunchFlagSet("internal-launch", &opts, true)

	expected := []string{
		"sync-fd",
		"rootfs",
		"workspace",
		"tmp-limit",
		"file-limit",
		"nofile-limit",
		"workspace-writable",
		"asan",
		"allow-lsan-ptrace",
	}
	for _, name := range expected {
		if fs.Lookup(name) == nil {
			t.Errorf("Flag %q não encontrada no comando internal-launch", name)
		}
	}
}

func TestCLIUnknownCommandReturnsError(t *testing.T) {
	if err := run([]string{"unknown-cmd"}); err == nil {
		t.Fatal("esperado erro para subcomando desconhecido, obtido nil")
	}
}
