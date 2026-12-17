package api

import (
	"encoding/json"
	"errors"
	"sige/internal/sandbox"
	"strings"
	"testing"
	"time"
)

func TestRunInterpreter_Success(t *testing.T) {
	mockSandbox := func(stdin string) (sandbox.ExecutionResult, error) {
		return sandbox.ExecutionResult{
			Stdout:           "Hello World\n",
			Stderr:           "",
			Status:           "success",
			ExitCode:         0,
			Duration:         15 * time.Millisecond,
			CPUUserTime:      5000 * time.Microsecond,
			CPUSystemTime:    2000 * time.Microsecond,
			MemoryPeak:       1024 * 1024,
			LimitMemoryBytes: 50 * 1024 * 1024,
		}, nil
	}

	resp := runInterpreter(mockSandbox, "")

	if resp.Mode != "interpreter" {
		t.Errorf("expected mode 'interpreter', got %q", resp.Mode)
	}
	if resp.Result != "PASS" {
		t.Errorf("expected result 'PASS', got %q", resp.Result)
	}
	if resp.Verdict != "AC" {
		t.Errorf("expected verdict 'AC', got %q", resp.Verdict)
	}
	if resp.PassedCount != 1 || resp.TotalCount != 1 {
		t.Errorf("expected 1/1 passed, got %d/%d", resp.PassedCount, resp.TotalCount)
	}
	if resp.Execution == nil || resp.Execution.Stdout != "Hello World\n" {
		t.Errorf("expected Execution.Stdout 'Hello World\\n', got %v", resp.Execution)
	}
}

func TestRunInterpreter_Failure(t *testing.T) {
	mockSandbox := func(stdin string) (sandbox.ExecutionResult, error) {
		return sandbox.ExecutionResult{
			Stdout:   "",
			Stderr:   "Traceback (most recent call last):\nZeroDivisionError",
			Status:   "failed",
			ExitCode: 1,
		}, errors.New("exit status 1")
	}

	resp := runInterpreter(mockSandbox, "")

	if resp.Result != "FAIL" {
		t.Errorf("expected result 'FAIL', got %q", resp.Result)
	}
	if resp.PassedCount != 0 {
		t.Errorf("expected 0 passed, got %d", resp.PassedCount)
	}
	if resp.ErrorType != "failed" {
		t.Errorf("expected error_type 'failed', got %q", resp.ErrorType)
	}
	if resp.Verdict != "RE" {
		t.Errorf("expected verdict 'RE', got %q", resp.Verdict)
	}
}

func TestRunSingleEvaluation_Pass(t *testing.T) {
	mockSandbox := func(stdin string) (sandbox.ExecutionResult, error) {
		return sandbox.ExecutionResult{
			Stdout:   "  42 \n",
			Status:   "success",
			ExitCode: 0,
		}, nil
	}

	resp := runSingleEvaluation(mockSandbox, "15 27", "42")

	if resp.Result != "PASS" {
		t.Errorf("expected result 'PASS', got %q", resp.Result)
	}
	if resp.PassedCount != 1 || resp.TotalCount != 1 {
		t.Errorf("expected 1/1 passed, got %d/%d", resp.PassedCount, resp.TotalCount)
	}
	if resp.Verdict != "AC" {
		t.Errorf("expected verdict 'AC', got %q", resp.Verdict)
	}
}

func TestRunSingleEvaluation_Mismatch(t *testing.T) {
	mockSandbox := func(stdin string) (sandbox.ExecutionResult, error) {
		return sandbox.ExecutionResult{
			Stdout:   "100\n",
			Status:   "success",
			ExitCode: 0,
		}, nil
	}

	resp := runSingleEvaluation(mockSandbox, "15 27", "42")

	if resp.Result != "FAIL" {
		t.Errorf("expected result 'FAIL', got %q", resp.Result)
	}
	if resp.ErrorType != "output_mismatch" {
		t.Errorf("expected error_type 'output_mismatch', got %q", resp.ErrorType)
	}
	if resp.PassedCount != 0 {
		t.Errorf("expected 0 passed, got %d", resp.PassedCount)
	}
	if resp.Verdict != "WA" {
		t.Errorf("expected verdict 'WA', got %q", resp.Verdict)
	}
	if resp.Expected != "42" || resp.Actual != "100\n" {
		t.Errorf("expected Expected='42' and Actual='100\\n', got %q / %q", resp.Expected, resp.Actual)
	}
}

func TestRunSingleEvaluation_Timeout(t *testing.T) {
	mockSandbox := func(stdin string) (sandbox.ExecutionResult, error) {
		return sandbox.ExecutionResult{
			Status:   "timeout",
			ExitCode: -1,
		}, errors.New("timeout")
	}

	resp := runSingleEvaluation(mockSandbox, "in", "out")

	if resp.Result != "FAIL" {
		t.Errorf("expected result 'FAIL', got %q", resp.Result)
	}
	if resp.ErrorType != "timeout" {
		t.Errorf("expected error_type 'timeout', got %q", resp.ErrorType)
	}
	if resp.Verdict != "TLE" {
		t.Errorf("expected verdict 'TLE', got %q", resp.Verdict)
	}
}

func TestRunMultiEvaluation_AllPass(t *testing.T) {
	mockSandbox := func(stdin string) (sandbox.ExecutionResult, error) {
		out := "ODD"
		if strings.TrimSpace(stdin) == "4" {
			out = "EVEN"
		}
		return sandbox.ExecutionResult{
			Stdout:   out + "\n",
			Status:   "success",
			ExitCode: 0,
		}, nil
	}

	testCases := []TestCase{
		{Stdin: "4", ExpectedStdout: "EVEN"},
		{Stdin: "7", ExpectedStdout: "ODD"},
	}

	resp := runMultiEvaluation(mockSandbox, testCases)

	if resp.Result != "PASS" {
		t.Errorf("expected result 'PASS', got %q", resp.Result)
	}
	if resp.PassedCount != 2 || resp.TotalCount != 2 {
		t.Errorf("expected 2/2 passed, got %d/%d", resp.PassedCount, resp.TotalCount)
	}
	if resp.Verdict != "AC" {
		t.Errorf("expected verdict 'AC', got %q", resp.Verdict)
	}
	if resp.FailedTestIndex != nil {
		t.Errorf("expected nil FailedTestIndex, got %v", *resp.FailedTestIndex)
	}
	if len(resp.Executions) != 2 {
		t.Fatalf("expected 2 items in Executions, got %d", len(resp.Executions))
	}
	if resp.Executions[0].Verdict != "AC" || !*resp.Executions[0].Passed {
		t.Errorf("expected test 0 to be AC, got %v", resp.Executions[0])
	}
	if *resp.Executions[0].Index != 0 || *resp.Executions[1].Index != 1 {
		t.Errorf("expected indices 0 and 1, got %v and %v", *resp.Executions[0].Index, *resp.Executions[1].Index)
	}

	// Testa serialização JSON garantindo que 'execution' é um array no multi_evaluation
	jsonData, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("erro ao serializar ExecuteResponse: %v", err)
	}
	var rawMap map[string]any
	if err := json.Unmarshal(jsonData, &rawMap); err != nil {
		t.Fatalf("erro ao deserializar JSON gerado: %v", err)
	}
	rawExec, ok := rawMap["execution"].([]any)
	if !ok || len(rawExec) != 2 {
		t.Fatalf("esperado execution serializado como array de 2 itens, obtido: %v", rawMap["execution"])
	}
	if rawMap["result"] != nil || rawMap["verdict"] != nil {
		t.Fatalf("esperado result e verdict omitidos no JSON de multi_evaluation, obtido: %v", rawMap)
	}
}

func TestRunMultiEvaluation_SecondFails(t *testing.T) {
	mockSandbox := func(stdin string) (sandbox.ExecutionResult, error) {
		if strings.TrimSpace(stdin) == "1" {
			return sandbox.ExecutionResult{Stdout: "OK\n", Status: "success"}, nil
		}
		return sandbox.ExecutionResult{Stdout: "WRONG\n", Status: "success"}, nil
	}

	testCases := []TestCase{
		{Stdin: "1", ExpectedStdout: "OK"},
		{Stdin: "2", ExpectedStdout: "EXPECTED_2"},
	}

	resp := runMultiEvaluation(mockSandbox, testCases)

	if resp.Result != "FAIL" {
		t.Errorf("expected result 'FAIL', got %q", resp.Result)
	}
	if resp.PassedCount != 1 || resp.TotalCount != 2 {
		t.Errorf("expected 1/2 passed, got %d/%d", resp.PassedCount, resp.TotalCount)
	}
	if resp.FailedTestIndex == nil || *resp.FailedTestIndex != 1 {
		t.Errorf("expected FailedTestIndex 1, got %v", resp.FailedTestIndex)
	}
	if resp.ErrorType != "output_mismatch" {
		t.Errorf("expected error_type 'output_mismatch', got %q", resp.ErrorType)
	}
	if resp.Expected != "EXPECTED_2" {
		t.Errorf("expected Expected='EXPECTED_2', got %q", resp.Expected)
	}
	if resp.Verdict != "WA" {
		t.Errorf("expected verdict 'WA', got %q", resp.Verdict)
	}
	if len(resp.Executions) != 2 {
		t.Fatalf("expected 2 items in Executions, got %d", len(resp.Executions))
	}
	if resp.Executions[0].Verdict != "AC" || !*resp.Executions[0].Passed {
		t.Errorf("expected test 0 to be AC, got %v", resp.Executions[0])
	}
	if resp.Executions[1].Verdict != "WA" || *resp.Executions[1].Passed {
		t.Errorf("expected test 1 to be WA, got %v", resp.Executions[1])
	}
	if resp.Executions[1].Stdout != "WRONG\n" || resp.Executions[1].ExpectedStdout != "EXPECTED_2" {
		t.Errorf("expected mismatch details in test 1, got %v", resp.Executions[1])
	}

	// Testa serialização JSON garantindo que 'execution' é um array no multi_evaluation
	jsonData, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("erro ao serializar ExecuteResponse: %v", err)
	}
	var rawMap map[string]any
	if err := json.Unmarshal(jsonData, &rawMap); err != nil {
		t.Fatalf("erro ao deserializar JSON gerado: %v", err)
	}
	rawExec, ok := rawMap["execution"].([]any)
	if !ok || len(rawExec) != 2 {
		t.Fatalf("esperado execution serializado como array de 2 itens, obtido: %v", rawMap["execution"])
	}
	if rawMap["result"] != nil || rawMap["verdict"] != nil || rawMap["error_type"] != nil || rawMap["expected"] != nil || rawMap["actual"] != nil {
		t.Fatalf("esperado result, verdict, error_type, expected, actual omitidos no JSON de multi_evaluation com erro, obtido: %v", rawMap)
	}
}

func TestRunMultiEvaluation_EmptyTestCases(t *testing.T) {
	mockSandbox := func(stdin string) (sandbox.ExecutionResult, error) {
		return sandbox.ExecutionResult{Status: "success"}, nil
	}

	resp := runMultiEvaluation(mockSandbox, []TestCase{})

	if resp.Result != "PASS" || resp.TotalCount != 0 {
		t.Errorf("expected PASS with TotalCount 0, got Result=%q TotalCount=%d", resp.Result, resp.TotalCount)
	}
	if resp.Verdict != "AC" {
		t.Errorf("expected verdict 'AC', got %q", resp.Verdict)
	}
}

func TestMultiEvaluation_CompilationErrorJSON(t *testing.T) {
	resp := ExecuteResponse{
		Mode:          "multi_evaluation",
		Result:        "FAIL",
		Verdict:       VerdictCE,
		ErrorType:     "compilation_error",
		PassedCount:   0,
		TotalCount:    2,
		CompileOutput: "solution.c:1:1: error: expected ';'",
	}

	raw, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("json.Marshal falhou: %v", err)
	}

	var rawMap map[string]any
	if err := json.Unmarshal(raw, &rawMap); err != nil {
		t.Fatalf("json.Unmarshal falhou: %v", err)
	}

	if rawMap["verdict"] != VerdictCE {
		t.Errorf("esperado verdict=%q, obtido %v", VerdictCE, rawMap["verdict"])
	}
	if rawMap["error_type"] != "compilation_error" {
		t.Errorf("esperado error_type='compilation_error', obtido %v", rawMap["error_type"])
	}
	if rawMap["compile_output"] != "solution.c:1:1: error: expected ';'" {
		t.Errorf("compile_output inesperado: %v", rawMap["compile_output"])
	}
	execSlice, ok := rawMap["execution"].([]any)
	if !ok || len(execSlice) != 0 {
		t.Errorf("esperado execution=[], obtido %T %v", rawMap["execution"], rawMap["execution"])
	}
}
