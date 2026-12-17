package api

import "sige/internal/diagnostics"

func buildCompileDiagnostics(req *ExecuteRequest, files map[string]string, locale, compileStderr string) []diagnostics.Diagnostic {
	return diagnostics.Analyze(diagnostics.Input{
		Language:      req.Language,
		Locale:        locale,
		Verdict:       VerdictCE,
		ErrorType:     "compilation_error",
		CompileOutput: compileStderr,
		Files:         files,
	})
}

func enrichExecuteResponseDiagnostics(resp *ExecuteResponse, req *ExecuteRequest, files map[string]string, locale string) {
	if resp == nil || req == nil {
		return
	}

	if resp.Mode == "multi_evaluation" {
		var compileWarnings []diagnostics.Diagnostic
		if resp.CompileOutput != "" && resp.Verdict != VerdictCE {
			compileWarnings = diagnostics.Analyze(diagnostics.Input{
				Language:      req.Language,
				Locale:        locale,
				Verdict:       VerdictAC,
				CompileOutput: resp.CompileOutput,
				Files:         files,
			})
		}

		for i := range resp.Executions {
			ex := &resp.Executions[i]
			if ex.Verdict == VerdictAC || ex.Verdict == VerdictWA {
				continue
			}
			ex.Diagnostics = diagnostics.Analyze(diagnostics.Input{
				Language:         req.Language,
				Locale:           locale,
				Verdict:          ex.Verdict,
				ErrorType:        ex.ErrorType,
				ExitCode:         ex.ExitCode,
				Stderr:           ex.Stderr,
				Files:            files,
				LimitTimeoutSec:  ex.LimitTimeoutSec,
				LimitMemoryBytes: ex.LimitMemoryBytes,
			})
		}

		var rootDiags []diagnostics.Diagnostic
		rootDiags = append(rootDiags, compileWarnings...)
		if resp.FailedTestIndex != nil && *resp.FailedTestIndex >= 0 && *resp.FailedTestIndex < len(resp.Executions) {
			rootDiags = append(rootDiags, resp.Executions[*resp.FailedTestIndex].Diagnostics...)
		}
		resp.Diagnostics = diagnostics.DeduplicateAndLimit(rootDiags, 3, 3)
		return
	}

	if resp.Execution == nil {
		return
	}

	diags := diagnostics.Analyze(diagnostics.Input{
		Language:         req.Language,
		Locale:           locale,
		Verdict:          resp.Verdict,
		ErrorType:        resp.ErrorType,
		ExitCode:         resp.Execution.ExitCode,
		CompileOutput:    resp.CompileOutput,
		Stderr:           resp.Execution.Stderr,
		Files:            files,
		LimitTimeoutSec:  resp.Execution.LimitTimeoutSec,
		LimitMemoryBytes: resp.Execution.LimitMemoryBytes,
	})
	resp.Diagnostics = diags
	if resp.Verdict != VerdictAC && resp.Verdict != VerdictWA {
		resp.Execution.Diagnostics = diags
	}
}
