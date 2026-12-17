package api

import (
	"context"
	"sige/internal/constants"
	"sige/internal/sandbox"
	"strings"
	"sync"
)

// maxConcurrentSandboxes limita a quantidade de sandboxes executados em paralelo.
const maxConcurrentSandboxes = 4

func toGraderExecution(res sandbox.ExecutionResult) GraderExecution {
	return GraderExecution{
		Stdout:           res.Stdout,
		Stderr:           res.Stderr,
		DurationMs:       res.Duration.Milliseconds(),
		CpuUserTimeUs:    res.CPUUserTime.Microseconds(),
		CpuSystemTimeUs:  res.CPUSystemTime.Microseconds(),
		MemoryPeak:       res.MemoryPeak,
		ExitCode:         res.ExitCode,
		Status:           res.Status,
		LimitMemoryBytes: res.LimitMemoryBytes,
		LimitCPU:         res.LimitCPU,
		LimitTimeoutSec:  res.LimitTimeoutSec,
		LimitFileSizeMax: res.LimitFileSizeMax,
		LimitOpenFiles:   res.LimitOpenFiles,
	}
}

// runInterpreter executa o código no modo interpretador e retorna o resultado da execução.
func runInterpreter(runSandbox func(string) (sandbox.ExecutionResult, error), stdin string) ExecuteResponse {
	res, execErr := runSandbox(stdin)

	var response ExecuteResponse
	response.Mode = "interpreter"
	response.TotalCount = 1

	execVal := toGraderExecution(res)
	exec := &execVal
	response.Execution = exec
	if execErr != nil || res.Status != "success" {
		response.Result = "FAIL"
		response.ErrorType = res.Status
		response.PassedCount = 0
	} else {
		response.Result = "PASS"
		response.PassedCount = 1
	}

	response.Verdict = DetermineVerdict(response.Result, response.ErrorType, exec)
	return response
}

// runSingleEvaluation avalia o código contra um caso de teste individual.
func runSingleEvaluation(runSandbox func(string) (sandbox.ExecutionResult, error), stdin, expectedStdout string) ExecuteResponse {
	res, execErr := runSandbox(stdin)

	var response ExecuteResponse
	response.Mode = "single_evaluation"
	response.TotalCount = 1

	failed := false
	var errorType string

	if execErr != nil || res.Status != "success" {
		failed = true
		errorType = res.Status
	} else {
		actualOut := strings.TrimSpace(res.Stdout)
		expectedOut := strings.TrimSpace(expectedStdout)
		if actualOut != expectedOut {
			failed = true
			errorType = "output_mismatch"
		}
	}

	execVal := toGraderExecution(res)
	exec := &execVal
	response.Execution = exec
	if failed {
		response.Result = "FAIL"
		response.ErrorType = errorType
		response.Expected = expectedStdout
		response.Actual = res.Stdout
		response.PassedCount = 0
	} else {
		response.Result = "PASS"
		response.PassedCount = 1
	}

	response.Verdict = DetermineVerdict(response.Result, response.ErrorType, exec)

	return response
}

type testResult struct {
	index      int
	failed     bool
	errorType  string
	execResult sandbox.ExecutionResult
	tc         TestCase
}

// runMultiEvaluation avalia o código contra múltiplos casos de teste concorrentemente.
func runMultiEvaluation(runSandbox func(string) (sandbox.ExecutionResult, error), testCases []TestCase) ExecuteResponse {
	return runMultiEvaluationContext(context.Background(), runSandbox, testCases, constants.DefaultMaxConcurrentTestCases)
}

// runMultiEvaluationContext avalia múltiplos casos de teste respeitando o cancelamento do context.
func runMultiEvaluationContext(ctx context.Context, runSandbox func(string) (sandbox.ExecutionResult, error), testCases []TestCase, maxConcurrent int) ExecuteResponse {
	if ctx == nil {
		ctx = context.Background()
	}
	if maxConcurrent <= 0 {
		maxConcurrent = constants.DefaultMaxConcurrentTestCases
	}
	var response ExecuteResponse
	response.Mode = "multi_evaluation"
	total := len(testCases)
	response.TotalCount = total

	if total == 0 {
		response.Result = "PASS"
		response.Verdict = VerdictAC
		response.PassedCount = 0
		response.Executions = []GraderExecution{}
		return response
	}

	results := make([]testResult, total)
	var wg sync.WaitGroup
	wg.Add(total)

	sem := make(chan struct{}, maxConcurrent)

	for i, tc := range testCases {
		go func(idx int, testCase TestCase) {
			defer wg.Done()

			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				results[idx] = testResult{
					index:     idx,
					failed:    true,
					errorType: "internal_error",
					execResult: sandbox.ExecutionResult{
						Status: "internal_error",
						Stderr: ctx.Err().Error(),
					},
					tc: testCase,
				}
				return
			}

			res, execErr := runSandbox(testCase.Stdin)

			failed := false
			var errorType string

			if execErr != nil || res.Status != "success" {
				failed = true
				errorType = res.Status
			} else {
				actualOut := strings.TrimSpace(res.Stdout)
				expectedOut := strings.TrimSpace(testCase.ExpectedStdout)
				if actualOut != expectedOut {
					failed = true
					errorType = "output_mismatch"
				}
			}

			results[idx] = testResult{
				index:      idx,
				failed:     failed,
				errorType:  errorType,
				execResult: res,
				tc:         testCase,
			}
		}(i, tc)
	}

	wg.Wait()

	passedCount := 0
	var firstFailure *testResult
	caseExecutions := make([]GraderExecution, total)

	for idx := range total {
		res := results[idx]
		caseIdx := idx
		passed := !res.failed

		var caseVerdict string
		if res.failed {
			caseVerdict = DetermineVerdict("FAIL", res.errorType, &GraderExecution{
				Status:   res.execResult.Status,
				ExitCode: res.execResult.ExitCode,
			})
			if firstFailure == nil {
				firstFailure = &results[idx]
			}
		} else {
			caseVerdict = VerdictAC
			passedCount++
		}

		item := toGraderExecution(res.execResult)
		item.Index = &caseIdx
		item.Verdict = caseVerdict
		item.Passed = &passed
		if res.failed {
			item.ErrorType = res.errorType
			item.ExpectedStdout = res.tc.ExpectedStdout
		}
		caseExecutions[idx] = item
	}

	response.PassedCount = passedCount
	response.Executions = caseExecutions

	if firstFailure != nil {
		failedIdx := firstFailure.index
		response.Result = "FAIL"
		response.ErrorType = firstFailure.errorType
		response.Expected = firstFailure.tc.ExpectedStdout
		response.Actual = firstFailure.execResult.Stdout
		response.FailedTestIndex = &failedIdx
		response.Execution = &caseExecutions[failedIdx]
		response.Verdict = DetermineVerdict(response.Result, response.ErrorType, &caseExecutions[failedIdx])
		return response
	}

	lastSuccess := caseExecutions[total-1]
	response.Execution = &lastSuccess
	response.Result = "PASS"
	response.Verdict = VerdictAC
	return response
}
