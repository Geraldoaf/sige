package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sige/internal/api/handlers"
	"testing"
)

func TestEnrichExecuteResponseDiagnostics_Bilingual(t *testing.T) {
	req := &ExecuteRequest{
		Language: "python",
		Code:     "print(x)\n",
	}
	resp := &ExecuteResponse{
		Mode:      "interpreter",
		Result:    "FAIL",
		Verdict:   VerdictRE,
		ErrorType: "failed",
		Execution: &GraderExecution{
			Status:   "failed",
			ExitCode: 1,
			Stderr: `Traceback (most recent call last):
  File "/workspace/main.py", line 1, in <module>
    print(x)
NameError: name 'x' is not defined`,
		},
	}

	enrichExecuteResponseDiagnostics(resp, req, extractSourceFilesMap(req), "pt-BR")
	if len(resp.Diagnostics) != 1 || resp.Diagnostics[0].Code != "name_not_defined" {
		t.Fatalf("expected pt-BR NameError diagnostic, got %+v", resp.Diagnostics)
	}
	if len(resp.Execution.Diagnostics) != 1 {
		t.Fatalf("expected Execution.Diagnostics populated")
	}

	// Em inglês
	enrichExecuteResponseDiagnostics(resp, req, extractSourceFilesMap(req), "en")
	if len(resp.Diagnostics) != 1 || resp.Diagnostics[0].Message != "Line 1: 'x' is not defined" {
		t.Fatalf("expected en NameError diagnostic, got %+v", resp.Diagnostics)
	}
}

func TestExecuteResponse_OmitDiagnosticsWhenEmpty(t *testing.T) {
	resp := ExecuteResponse{
		Mode:        "interpreter",
		Result:      "PASS",
		Verdict:     VerdictAC,
		PassedCount: 1,
		TotalCount:  1,
		Execution:   &GraderExecution{Status: "success", ExitCode: 0},
	}
	raw, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}
	if _, exists := m["diagnostics"]; exists {
		t.Errorf("expected 'diagnostics' key to be omitted when empty, got %v", m["diagnostics"])
	}
}

func TestValidateHandler_AutoSanitize(t *testing.T) {
	// C com auto_sanitize: true -> 200 OK
	bodyC, _ := json.Marshal(map[string]any{
		"language":      "c",
		"code":          "int main(){return 0;}",
		"auto_sanitize": true,
	})
	reqC, _ := http.NewRequest(http.MethodPost, "/validate", bytes.NewBuffer(bodyC))
	rrC := httptest.NewRecorder()
	handlers.HandleValidate(rrC, reqC)
	if rrC.Code != http.StatusOK {
		t.Fatalf("expected 200 for C auto_sanitize, got %d: %s", rrC.Code, rrC.Body.String())
	}

	// Python com auto_sanitize: true -> 400 Bad Request
	bodyPy, _ := json.Marshal(map[string]any{
		"language":      "python",
		"code":          "print(1)",
		"auto_sanitize": true,
	})
	reqPy, _ := http.NewRequest(http.MethodPost, "/validate", bytes.NewBuffer(bodyPy))
	rrPy := httptest.NewRecorder()
	handlers.HandleValidate(rrPy, reqPy)
	if rrPy.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for Python auto_sanitize, got %d: %s", rrPy.Code, rrPy.Body.String())
	}
}
