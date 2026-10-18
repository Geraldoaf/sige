package handlers

import (
	"net/http"
	"sige/internal/api/presenter"
	"sige/internal/engine"
	"sync/atomic"
	"time"
)

var (
	startTime       = time.Now()
	totalExecutions int64

	successExecutions int64
	failedExecutions  int64
	timeoutExecutions int64
	oomExecutions     int64

	countAC  int64
	countWA  int64
	countCE  int64
	countRE  int64
	countTLE int64
	countMLE int64
	countOLE int64
	countFO  int64
	countIE  int64
)

// RecordExecution contabiliza o desfecho de uma execução no sandbox, atualizando os vereditos da Tabela 5.
func RecordExecution(statusOrVerdict string) {
	atomic.AddInt64(&totalExecutions, 1)
	switch statusOrVerdict {
	case "AC", "success", "PASS", "completed":
		atomic.AddInt64(&successExecutions, 1)
		atomic.AddInt64(&countAC, 1)
	case "WA", "output_mismatch":
		atomic.AddInt64(&failedExecutions, 1)
		atomic.AddInt64(&countWA, 1)
	case "CE", "compilation_error":
		atomic.AddInt64(&failedExecutions, 1)
		atomic.AddInt64(&countCE, 1)
	case "TLE", "timeout":
		atomic.AddInt64(&failedExecutions, 1)
		atomic.AddInt64(&timeoutExecutions, 1)
		atomic.AddInt64(&countTLE, 1)
	case "MLE", "oom":
		atomic.AddInt64(&failedExecutions, 1)
		atomic.AddInt64(&oomExecutions, 1)
		atomic.AddInt64(&countMLE, 1)
	case "OLE", "output_limit_exceeded", "file_size_exceeded":
		atomic.AddInt64(&failedExecutions, 1)
		atomic.AddInt64(&countOLE, 1)
	case "FO", "forbidden_operation", "seccomp_blocked":
		atomic.AddInt64(&failedExecutions, 1)
		atomic.AddInt64(&countFO, 1)
	case "IE", "internal_error", "at_capacity":
		atomic.AddInt64(&failedExecutions, 1)
		atomic.AddInt64(&countIE, 1)
	case "RE":
		atomic.AddInt64(&failedExecutions, 1)
		atomic.AddInt64(&countRE, 1)
	default:
		atomic.AddInt64(&failedExecutions, 1)
		atomic.AddInt64(&countRE, 1)
	}
}

// HandleMetrics retorna dados estatísticos de saúde operacional e execuções.
func HandleMetrics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		presenter.RenderError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "HTTP method not allowed", nil)
		return
	}

	active, total := engine.GlobalPool().Stats()

	presenter.RenderJSON(w, http.StatusOK, map[string]any{
		"uptime_seconds":   int(time.Since(startTime).Seconds()),
		"total_executions": atomic.LoadInt64(&totalExecutions),
		"verdicts": map[string]int64{
			"AC":  atomic.LoadInt64(&countAC),
			"WA":  atomic.LoadInt64(&countWA),
			"CE":  atomic.LoadInt64(&countCE),
			"RE":  atomic.LoadInt64(&countRE),
			"TLE": atomic.LoadInt64(&countTLE),
			"MLE": atomic.LoadInt64(&countMLE),
			"OLE": atomic.LoadInt64(&countOLE),
			"FO":  atomic.LoadInt64(&countFO),
			"IE":  atomic.LoadInt64(&countIE),
		},
		"executions": map[string]int64{
			"total":   atomic.LoadInt64(&totalExecutions),
			"success": atomic.LoadInt64(&successExecutions),
			"failed":  atomic.LoadInt64(&failedExecutions),
			"timeout": atomic.LoadInt64(&timeoutExecutions),
			"oom":     atomic.LoadInt64(&oomExecutions),
		},
		"sandboxes": map[string]any{
			"active": active,
			"limit":  total,
		},
	})
}
