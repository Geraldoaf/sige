package api

import (
	"bytes"
	"encoding/json"
	"sige/internal/diagnostics"
	"sige/internal/sandbox"
)

// FileEntry é um alias para sandbox.FileEntry garantindo compatibilidade entre os pacotes.
type FileEntry = sandbox.FileEntry

// CompileFlags é um alias para sandbox.CompileFlags permitindo deserialização flexível de flags.
type CompileFlags = sandbox.CompileFlags

type TestCase struct {
	Stdin          string `json:"stdin"`
	ExpectedStdout string `json:"expected_stdout"`
}

type ExecuteRequest struct {
	Mode           string       `json:"mode,omitempty"`
	Language       string       `json:"language"`
	Files          []FileEntry  `json:"files,omitempty"`
	Code           string       `json:"code,omitempty"`
	FileBase64     string       `json:"file_base64,omitempty"`
	Filename       string       `json:"filename,omitempty"`
	CompileFlags   CompileFlags `json:"compile_flags,omitempty"`
	CompilerFlags  CompileFlags `json:"compiler_flags,omitempty"`
	Flags          CompileFlags `json:"flags,omitempty"`
	AutoSanitize   bool         `json:"auto_sanitize,omitempty"`
	Stdin          string       `json:"stdin"`
	ExpectedStdout string       `json:"expected_stdout"`
	TestCases      []TestCase   `json:"test_cases"`

	MemoryMB      int64  `json:"memory_mb"`
	CPU           string `json:"cpu"`
	TimeoutSec    int    `json:"timeout_sec"`
	TmpLimitMB    int    `json:"tmp_limit_mb"`
	MaxFileSizeMB int    `json:"max_file_size_mb"`
	MaxOpenFiles  int    `json:"max_open_files"`
}

func (r *ExecuteRequest) GetCompileFlags() []string {
	if len(r.CompileFlags) > 0 {
		return r.CompileFlags
	}
	if len(r.CompilerFlags) > 0 {
		return r.CompilerFlags
	}
	return r.Flags
}

type GraderExecution struct {
	Index            *int   `json:"index,omitempty"`
	Verdict          string `json:"verdict,omitempty"`
	Passed           *bool  `json:"passed,omitempty"`
	ErrorType        string `json:"error_type,omitempty"`
	ExpectedStdout   string `json:"expected_stdout,omitempty"`
	Stdout           string `json:"stdout"`
	Stderr           string `json:"stderr"`
	DurationMs       int64  `json:"duration_ms"`
	CpuUserTimeUs    int64  `json:"cpu_user_time_us"`
	CpuSystemTimeUs  int64  `json:"cpu_system_time_us"`
	MemoryPeak       int64  `json:"memory_peak_bytes"`
	ExitCode         int    `json:"exit_code"`
	Status           string `json:"status"`
	LimitMemoryBytes int64  `json:"limit_memory_bytes,omitempty"`
	LimitCPU         string `json:"limit_cpu,omitempty"`
	LimitTimeoutSec  int    `json:"limit_timeout_sec,omitempty"`
	LimitFileSizeMax int64                    `json:"limit_file_size_bytes,omitempty"`
	LimitOpenFiles   int                      `json:"limit_open_files,omitempty"`
	Diagnostics      []diagnostics.Diagnostic `json:"diagnostics,omitempty"`
}

type ExecuteResponse struct {
	Mode            string            `json:"mode"`
	Result          string            `json:"result,omitempty"`
	Verdict         string            `json:"verdict,omitempty"`
	ErrorType       string            `json:"error_type,omitempty"`
	Expected        string            `json:"expected,omitempty"`
	Actual          string            `json:"actual,omitempty"`
	FailedTestIndex *int              `json:"failed_test_index,omitempty"`
	PassedCount     int               `json:"passed_count"`
	TotalCount      int               `json:"total_count"`
	CompileOutput   string                   `json:"compile_output,omitempty"`
	Diagnostics     []diagnostics.Diagnostic `json:"diagnostics,omitempty"`
	Execution       *GraderExecution         `json:"-"`
	Executions      []GraderExecution `json:"-"`
}

func (r ExecuteResponse) MarshalJSON() ([]byte, error) {
	if r.Mode == "multi_evaluation" {
		aux := struct {
			Mode            string            `json:"mode"`
			Verdict         string            `json:"verdict,omitempty"`
			ErrorType       string            `json:"error_type,omitempty"`
			FailedTestIndex *int              `json:"failed_test_index,omitempty"`
			PassedCount     int               `json:"passed_count"`
			TotalCount      int               `json:"total_count"`
			CompileOutput   string                   `json:"compile_output,omitempty"`
			Diagnostics     []diagnostics.Diagnostic `json:"diagnostics,omitempty"`
			Execution       []GraderExecution        `json:"execution"`
		}{
			Mode:            r.Mode,
			FailedTestIndex: r.FailedTestIndex,
			PassedCount:     r.PassedCount,
			TotalCount:      r.TotalCount,
			CompileOutput:   r.CompileOutput,
			Diagnostics:     r.Diagnostics,
			Execution:       r.Executions,
		}
		if r.Verdict == VerdictCE || r.ErrorType == "compilation_error" {
			aux.Verdict = r.Verdict
			aux.ErrorType = r.ErrorType
		}
		if aux.Execution == nil {
			aux.Execution = []GraderExecution{}
		}
		return json.Marshal(aux)
	}

	type Alias ExecuteResponse
	aux := struct {
		Alias
		Execution any `json:"execution,omitempty"`
	}{
		Alias: Alias(r),
	}
	if r.Execution != nil {
		aux.Execution = r.Execution
	}
	return json.Marshal(aux)
}

func (r *ExecuteResponse) UnmarshalJSON(data []byte) error {
	type Alias ExecuteResponse
	aux := struct {
		*Alias
		RawExecution json.RawMessage `json:"execution,omitempty"`
	}{
		Alias: (*Alias)(r),
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	if len(aux.RawExecution) > 0 {
		trimmed := bytes.TrimSpace(aux.RawExecution)
		if len(trimmed) > 0 && trimmed[0] == '[' {
			var list []GraderExecution
			if err := json.Unmarshal(trimmed, &list); err == nil {
				r.Executions = list
				if r.FailedTestIndex != nil && *r.FailedTestIndex >= 0 && *r.FailedTestIndex < len(list) {
					r.Execution = &list[*r.FailedTestIndex]
				} else if len(list) > 0 {
					r.Execution = &list[len(list)-1]
				}
				if r.Verdict == "" && r.Execution != nil {
					r.Verdict = r.Execution.Verdict
				}
				if r.Result == "" {
					if r.PassedCount == r.TotalCount {
						r.Result = "PASS"
					} else {
						r.Result = "FAIL"
					}
				}
			}
		} else if len(trimmed) > 0 && trimmed[0] == '{' {
			var single GraderExecution
			if err := json.Unmarshal(trimmed, &single); err == nil {
				r.Execution = &single
			}
		}
	}
	return nil
}
