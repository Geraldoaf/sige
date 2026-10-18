package api_test

import (
	"sige/internal/api"
	"testing"
)

func TestDetermineVerdict_AllTable5Cases(t *testing.T) {
	tests := []struct {
		name      string
		result    string
		errorType string
		exec      *api.GraderExecution
		expected  string
		nameDesc  string
		classDesc string
	}{
		{
			name:      "Accepted_SingleEval",
			result:    "PASS",
			errorType: "",
			exec:      &api.GraderExecution{Status: "success", ExitCode: 0},
			expected:  api.VerdictAC,
			nameDesc:  "Accepted",
			classDesc: "Sucesso Funcional",
		},
		{
			name:      "Accepted_Interpreter",
			result:    "PASS",
			errorType: "",
			exec:      &api.GraderExecution{Status: "success", ExitCode: 0},
			expected:  api.VerdictAC,
			nameDesc:  "Accepted",
			classDesc: "Sucesso Funcional",
		},
		{
			name:      "WrongAnswer",
			result:    "FAIL",
			errorType: "output_mismatch",
			exec:      &api.GraderExecution{Status: "success", ExitCode: 0},
			expected:  api.VerdictWA,
			nameDesc:  "Wrong Answer",
			classDesc: "Erro Lógico",
		},
		{
			name:      "CompilationError",
			result:    "FAIL",
			errorType: "compilation_error",
			exec:      &api.GraderExecution{Status: "compilation_error", Stderr: "syntax error"},
			expected:  api.VerdictCE,
			nameDesc:  "Compilation Error",
			classDesc: "Falha de Compilação",
		},
		{
			name:      "RuntimeError_Exception",
			result:    "FAIL",
			errorType: "failed",
			exec:      &api.GraderExecution{Status: "failed", ExitCode: 1},
			expected:  api.VerdictRE,
			nameDesc:  "Runtime Error",
			classDesc: "Erro de Execução",
		},
		{
			name:      "TimeLimitExceeded",
			result:    "FAIL",
			errorType: "timeout",
			exec:      &api.GraderExecution{Status: "timeout", ExitCode: -1},
			expected:  api.VerdictTLE,
			nameDesc:  "Time Limit Exceeded",
			classDesc: "Limite de Tempo",
		},
		{
			name:      "MemoryLimitExceeded",
			result:    "FAIL",
			errorType: "oom",
			exec:      &api.GraderExecution{Status: "oom", ExitCode: 137},
			expected:  api.VerdictMLE,
			nameDesc:  "Memory Limit Exceeded",
			classDesc: "Limite de Memória",
		},
		{
			name:      "OutputLimitExceeded_LimitedBuffer",
			result:    "FAIL",
			errorType: "output_limit_exceeded",
			exec:      &api.GraderExecution{Status: "output_limit_exceeded", ExitCode: -1},
			expected:  api.VerdictOLE,
			nameDesc:  "Output Limit Exceeded",
			classDesc: "Limite de Saída",
		},
		{
			name:      "OutputLimitExceeded_FileSize",
			result:    "FAIL",
			errorType: "file_size_exceeded",
			exec:      &api.GraderExecution{Status: "file_size_exceeded", ExitCode: 153},
			expected:  api.VerdictOLE,
			nameDesc:  "Output Limit Exceeded",
			classDesc: "Limite de Saída",
		},
		{
			name:      "ForbiddenOperation_SigsysStatus",
			result:    "FAIL",
			errorType: "forbidden_operation",
			exec:      &api.GraderExecution{Status: "forbidden_operation", ExitCode: 159},
			expected:  api.VerdictFO,
			nameDesc:  "Forbidden Operation",
			classDesc: "Violação de Segurança",
		},
		{
			name:      "ForbiddenOperation_SigsysExitCode",
			result:    "FAIL",
			errorType: "failed",
			exec:      &api.GraderExecution{Status: "failed", ExitCode: 159},
			expected:  api.VerdictFO,
			nameDesc:  "Forbidden Operation",
			classDesc: "Violação de Segurança",
		},
		{
			name:      "InternalError_Capacity",
			result:    "FAIL",
			errorType: "at_capacity",
			exec:      nil,
			expected:  api.VerdictIE,
			nameDesc:  "Internal Error",
			classDesc: "Falha de Infraestrutura",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := api.DetermineVerdict(tt.result, tt.errorType, tt.exec)
			if got != tt.expected {
				t.Errorf("DetermineVerdict() = %q, esperado %q", got, tt.expected)
			}
			if name := api.VerdictName(got); name != tt.nameDesc {
				t.Errorf("VerdictName() = %q, esperado %q", name, tt.nameDesc)
			}
			if class := api.VerdictClassification(got); class != tt.classDesc {
				t.Errorf("VerdictClassification() = %q, esperado %q", class, tt.classDesc)
			}
		})
	}
}
