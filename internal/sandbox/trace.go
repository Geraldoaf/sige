package sandbox

import (
	"os"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

// PhaseTimings armazena durações monotônicas (em nanossegundos) das subfases do SIGE
// quando SIGE_TRACE_PHASES=1 está ativo.
type PhaseTimings struct {
	Subphase1Ns  int64
	Subphase2Ns  int64
	Subphase3aNs int64
	UserExecNs   int64
	Subphase3bNs int64
	TotalNs      int64
	SyncDoneNs   int64
	UserEndNs    int64
}

// LastVfsDoneNs registra o instante monotônico logo após pivot_root e chdir("/workspace")
// dentro do processo internal-launch-ns-child quando SIGE_TRACE_PHASES=1.
var LastVfsDoneNs int64

// TracePhasesEnabled indica se a instrumentação fina por subfase está habilitada.
func TracePhasesEnabled() bool {
	return os.Getenv("SIGE_TRACE_PHASES") == "1"
}

// MonoNowNs retorna o relógio monotônico do kernel Linux (CLOCK_MONOTONIC) em nanossegundos.
func MonoNowNs() int64 {
	var ts syscall.Timespec
	_, _, _ = syscall.Syscall(syscall.SYS_CLOCK_GETTIME, 1, uintptr(unsafe.Pointer(&ts)), 0)
	return ts.Sec*1_000_000_000 + ts.Nsec
}

func parseSigeTrace(stderr string) (cleanStderr string, tNsStart, tVfsDone, tSeccompDone, tUserStart, tUserEnd int64, ok bool) {
	lines := strings.Split(stderr, "\n")
	kept := make([]string, 0, len(lines))
	for _, line := range lines {
		if strings.HasPrefix(line, "SIGE_TRACE ") {
			fields := strings.Fields(line)
			if len(fields) == 6 {
				v1, e1 := strconv.ParseInt(fields[1], 10, 64)
				v2, e2 := strconv.ParseInt(fields[2], 10, 64)
				v3, e3 := strconv.ParseInt(fields[3], 10, 64)
				v4, e4 := strconv.ParseInt(fields[4], 10, 64)
				v5, e5 := strconv.ParseInt(fields[5], 10, 64)
				if e1 == nil && e2 == nil && e3 == nil && e4 == nil && e5 == nil {
					tNsStart, tVfsDone, tSeccompDone, tUserStart, tUserEnd = v1, v2, v3, v4, v5
					ok = true
					continue
				}
			}
		}
		kept = append(kept, line)
	}
	return strings.TrimRight(strings.Join(kept, "\n"), "\n"), tNsStart, tVfsDone, tSeccompDone, tUserStart, tUserEnd, ok
}
