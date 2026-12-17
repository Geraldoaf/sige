package sandbox

import (
	"context"
	"fmt"
	"os"
	"regexp"

	"sige/internal/cgroups"
)

var validSandboxNameRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

// Execute valida os parâmetros, cria o cgroup e executa o comando no sandbox.
func Execute(config Config, command string, args []string) (ExecutionResult, error) {
	return ExecuteContext(context.Background(), config, command, args)
}

// ExecuteContext valida os parâmetros, cria o cgroup e executa o comando herdando o cancelamento do context informado.
func ExecuteContext(ctx context.Context, config Config, command string, args []string) (ExecutionResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if !validSandboxNameRegex.MatchString(config.Name) {
		return ExecutionResult{}, fmt.Errorf("invalid sandbox name '%s': must contain only alphanumeric characters, hyphens, and underscores", config.Name)
	}

	if !cgroups.VerifyCgroupsVersion() {
		return ExecutionResult{}, fmt.Errorf("system does not support cgroup v2 or is not in Unified Mode")
	}

	// Teto global de sandboxes simultâneos. Fica aqui, e não na camada HTTP,
	// porque este é o ponto único por onde passam TODOS os caminhos: os três
	// modos da API, a compilação C/C++ e o CLI run-task.
	release, err := acquireSlotContext(ctx)
	if err != nil {
		return ExecutionResult{Status: "at_capacity"}, err
	}
	defer release()

	memBytes := config.GetMemoryBytes()
	cpuFormatted := config.GetFormattedCPU()

	t0 := MonoNowNs()
	mgr, err := cgroups.CreateCgroupWithPIDLimit(config.Name, memBytes, cpuFormatted, config.PIDLimit)
	if err != nil {
		return ExecutionResult{}, fmt.Errorf("error creating cgroup: %w", err)
	}

	res, runErr := RunContext(ctx, mgr, config, command, args...)
	if cleanupErr := cgroups.KillAndDeleteCgroup(config.Name); cleanupErr != nil {
		fmt.Fprintf(os.Stderr, "[SIGE] Warning: failed to clean up execution cgroup: %v\n", cleanupErr)
	}
	if TracePhasesEnabled() && res.Phases != nil {
		tDone := MonoNowNs()
		res.Phases.Subphase3bNs = tDone - res.Phases.UserEndNs
		res.Phases.TotalNs = tDone - t0
		if res.Phases.SyncDoneNs > 0 {
			res.Phases.Subphase1Ns = res.Phases.SyncDoneNs - t0
		}
	}
	return res, runErr
}
