package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"

	"sige/internal/constants"
	"sige/internal/sandbox"
)

type Summary struct {
	Benchmark       string  `json:"benchmark"`
	N               int     `json:"n"`
	MeanMs          float64 `json:"mean_ms"`
	StdevMs         float64 `json:"stdev_ms"`
	MedianMs        float64 `json:"median_ms"`
	P95Ms           float64 `json:"p95_ms"`
	Sub1MeanMs      float64 `json:"subphase1_mean_ms,omitempty"`
	Sub1StdevMs     float64 `json:"subphase1_stdev_ms,omitempty"`
	Sub1MedianMs    float64 `json:"subphase1_median_ms,omitempty"`
	Sub1P95Ms       float64 `json:"subphase1_p95_ms,omitempty"`
	Sub2MeanMs      float64 `json:"subphase2_mean_ms,omitempty"`
	Sub2StdevMs     float64 `json:"subphase2_stdev_ms,omitempty"`
	Sub2MedianMs    float64 `json:"subphase2_median_ms,omitempty"`
	Sub2P95Ms       float64 `json:"subphase2_p95_ms,omitempty"`
	Sub3aMeanMs     float64 `json:"subphase3a_mean_ms,omitempty"`
	Sub3aStdevMs    float64 `json:"subphase3a_stdev_ms,omitempty"`
	Sub3aMedianMs   float64 `json:"subphase3a_median_ms,omitempty"`
	Sub3aP95Ms      float64 `json:"subphase3a_p95_ms,omitempty"`
	UserExecMeanMs  float64 `json:"user_exec_mean_ms,omitempty"`
	Sub3bMeanMs     float64 `json:"subphase3b_mean_ms,omitempty"`
	Sub3bStdevMs    float64 `json:"subphase3b_stdev_ms,omitempty"`
	Sub3bMedianMs   float64 `json:"subphase3b_median_ms,omitempty"`
	Sub3bP95Ms      float64 `json:"subphase3b_p95_ms,omitempty"`
	Sub3TotalMeanMs float64 `json:"subphase3_total_mean_ms,omitempty"`
	OverheadMeanMs  float64 `json:"overhead_mean_ms,omitempty"`
	MemPeakMeanMB   float64 `json:"mem_peak_mean_mb"`
	MemPeakMaxMB    float64 `json:"mem_peak_max_mb"`
	MaxRssMeanMB    float64 `json:"maxrss_mean_mb,omitempty"`
}

func stats(vals []float64) (mean, stdev, median, p95 float64) {
	if len(vals) == 0 {
		return 0, 0, 0, 0
	}
	var sum float64
	for _, v := range vals {
		sum += v
	}
	mean = sum / float64(len(vals))
	var sq float64
	for _, v := range vals {
		d := v - mean
		sq += d * d
	}
	if len(vals) > 1 {
		stdev = math.Sqrt(sq / float64(len(vals)-1))
	}
	cp := append([]float64(nil), vals...)
	sort.Float64s(cp)
	mid := len(cp) / 2
	if len(cp)%2 == 0 {
		median = (cp[mid-1] + cp[mid]) / 2.0
	} else {
		median = cp[mid]
	}
	idx := int(math.Ceil(0.95*float64(len(cp)))) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(cp) {
		idx = len(cp) - 1
	}
	p95 = cp[idx]
	return
}

func runNativeLatency(name string, warmup, iters int, cmdPath string, args []string, w *csv.Writer) Summary {
	for i := 0; i < warmup; i++ {
		if err := exec.Command(cmdPath, args...).Run(); err != nil {
			panic(fmt.Sprintf("%s warmup failed: %v", name, err))
		}
	}
	var lats []float64
	for i := 0; i < iters; i++ {
		t0 := sandbox.MonoNowNs()
		err := exec.Command(cmdPath, args...).Run()
		t1 := sandbox.MonoNowNs()
		if err != nil {
			panic(fmt.Sprintf("%s iter %d failed: %v", name, i, err))
		}
		ms := float64(t1-t0) / 1e6
		lats = append(lats, ms)
		_ = w.Write([]string{name, strconv.Itoa(i + 1), fmt.Sprintf("%.6f", ms), "", "", "", "", "", "", ""})
	}
	m, s, med, p95 := stats(lats)
	return Summary{Benchmark: name, N: iters, MeanMs: m, StdevMs: s, MedianMs: med, P95Ms: p95}
}

func runNativeCgroupMemory(name string, warmup, iters int, cmdPath string, args []string, w *csv.Writer) (peakMeanMB, peakMaxMB, rssMeanMB float64) {
	runOnce := func(idx int) (peakMB, rssMB float64) {
		cgDir := fmt.Sprintf("/sys/fs/cgroup/sige/native-bench-%d", idx)
		if err := os.Mkdir(cgDir, 0755); err != nil {
			panic(fmt.Sprintf("mkdir cgroup %s: %v", cgDir, err))
		}
		defer os.Remove(cgDir)

		f, err := os.Open(cgDir)
		if err != nil {
			panic(fmt.Sprintf("open cgroup %s: %v", cgDir, err))
		}
		cmd := exec.Command(cmdPath, args...)
		cmd.SysProcAttr = &syscall.SysProcAttr{
			UseCgroupFD: true,
			CgroupFD:    int(f.Fd()),
		}
		err = cmd.Run()
		f.Close()
		if err != nil {
			panic(fmt.Sprintf("%s UseCgroupFD failed: %v", name, err))
		}
		data, err := os.ReadFile(filepath.Join(cgDir, "memory.peak"))
		if err != nil {
			panic(fmt.Sprintf("read memory.peak: %v", err))
		}
		val, _ := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64)
		peakMB = float64(val) / (1024.0 * 1024.0)
		if ru, ok := cmd.ProcessState.SysUsage().(*syscall.Rusage); ok {
			rssMB = float64(ru.Maxrss) / 1024.0
		}
		return peakMB, rssMB
	}

	for i := 0; i < warmup; i++ {
		runOnce(1000 + i)
	}
	var peaks, rsss []float64
	for i := 0; i < iters; i++ {
		p, r := runOnce(2000 + i)
		peaks = append(peaks, p)
		rsss = append(rsss, r)
		_ = w.Write([]string{name, strconv.Itoa(i + 1), "", "", "", "", "", "", fmt.Sprintf("%.6f", p), fmt.Sprintf("%.6f", r)})
	}
	pm, _, _, _ := stats(peaks)
	rm, _, _, _ := stats(rsss)
	var pmax float64
	for _, v := range peaks {
		if v > pmax {
			pmax = v
		}
	}
	return pm, pmax, rm
}

func runSigeBench(name string, warmup, iters int, cfg sandbox.Config, cmdStr string, args []string, beforeIter func(), w *csv.Writer) Summary {
	for i := 0; i < warmup; i++ {
		if beforeIter != nil {
			beforeIter()
		}
		c := cfg
		c.Name = fmt.Sprintf("bench-w-%d", i)
		res, err := sandbox.Execute(c, cmdStr, args)
		if err != nil || res.ExitCode != 0 {
			panic(fmt.Sprintf("%s warmup failed: err=%v exit=%d stderr=%s", name, err, res.ExitCode, res.Stderr))
		}
	}

	var tot, s1, s2, s3a, uex, s3b, s3tot, ovh, peaks []float64
	for i := 0; i < iters; i++ {
		if beforeIter != nil {
			beforeIter()
		}
		c := cfg
		c.Name = fmt.Sprintf("bench-r-%d", i)
		res, err := sandbox.Execute(c, cmdStr, args)
		if err != nil || res.ExitCode != 0 || res.Phases == nil {
			panic(fmt.Sprintf("%s iter %d failed: err=%v exit=%d phases=%v stderr=%s", name, i, err, res.ExitCode, res.Phases, res.Stderr))
		}
		p := res.Phases
		if p.Subphase1Ns+p.Subphase2Ns+p.Subphase3aNs+p.UserExecNs+p.Subphase3bNs != p.TotalNs {
			panic(fmt.Sprintf("algebraic mismatch in %s iter %d", name, i))
		}
		tMs := float64(p.TotalNs) / 1e6
		s1Ms := float64(p.Subphase1Ns) / 1e6
		s2Ms := float64(p.Subphase2Ns) / 1e6
		s3aMs := float64(p.Subphase3aNs) / 1e6
		uMs := float64(p.UserExecNs) / 1e6
		s3bMs := float64(p.Subphase3bNs) / 1e6
		s3TotMs := s3aMs + s3bMs
		ovhMs := tMs - uMs
		peakMB := float64(res.MemoryPeak) / (1024.0 * 1024.0)

		tot = append(tot, tMs)
		s1 = append(s1, s1Ms)
		s2 = append(s2, s2Ms)
		s3a = append(s3a, s3aMs)
		uex = append(uex, uMs)
		s3b = append(s3b, s3bMs)
		s3tot = append(s3tot, s3TotMs)
		ovh = append(ovh, ovhMs)
		peaks = append(peaks, peakMB)

		_ = w.Write([]string{
			name, strconv.Itoa(i + 1),
			fmt.Sprintf("%.6f", tMs),
			fmt.Sprintf("%.6f", s1Ms),
			fmt.Sprintf("%.6f", s2Ms),
			fmt.Sprintf("%.6f", s3aMs),
			fmt.Sprintf("%.6f", uMs),
			fmt.Sprintf("%.6f", s3bMs),
			fmt.Sprintf("%.6f", peakMB),
			"",
		})
	}

	m, sd, med, p95 := stats(tot)
	s1m, s1sd, s1med, s1p95 := stats(s1)
	s2m, s2sd, s2med, s2p95 := stats(s2)
	s3am, s3asd, s3amed, s3ap95 := stats(s3a)
	um, _, _, _ := stats(uex)
	s3bm, s3bsd, s3bmed, s3bp95 := stats(s3b)
	s3tm, _, _, _ := stats(s3tot)
	ovhm, _, _, _ := stats(ovh)
	pm, _, _, _ := stats(peaks)
	var pmax float64
	for _, v := range peaks {
		if v > pmax {
			pmax = v
		}
	}
	return Summary{
		Benchmark: name, N: iters,
		MeanMs: m, StdevMs: sd, MedianMs: med, P95Ms: p95,
		Sub1MeanMs: s1m, Sub1StdevMs: s1sd, Sub1MedianMs: s1med, Sub1P95Ms: s1p95,
		Sub2MeanMs: s2m, Sub2StdevMs: s2sd, Sub2MedianMs: s2med, Sub2P95Ms: s2p95,
		Sub3aMeanMs: s3am, Sub3aStdevMs: s3asd, Sub3aMedianMs: s3amed, Sub3aP95Ms: s3ap95,
		UserExecMeanMs: um,
		Sub3bMeanMs:    s3bm, Sub3bStdevMs: s3bsd, Sub3bMedianMs: s3bmed, Sub3bP95Ms: s3bp95,
		Sub3TotalMeanMs: s3tm,
		OverheadMeanMs:  ovhm,
		MemPeakMeanMB:   pm, MemPeakMaxMB: pmax,
	}
}

func main() {
	outDir := flag.String("out", "/tmp/bench_results", "output directory")
	flag.Parse()
	if err := os.MkdirAll(*outDir, 0755); err != nil {
		panic(err)
	}

	// Prepare workspaces
	wsC := "/tmp/bench_ws_c"
	wsPy := "/tmp/bench_ws_py"
	wsQs := "/tmp/bench_ws_qs"
	wsCompile := "/tmp/bench_ws_compile"
	for _, d := range []string{wsC, wsPy, wsQs, wsCompile} {
		_ = os.RemoveAll(d)
		if err := os.MkdirAll(d, 0777); err != nil {
			panic(err)
		}
		_ = os.Chmod(d, 0777)
	}

	cSrc := filepath.Join(wsCompile, "solution.c")
	if err := os.WriteFile(cSrc, []byte("int main(void){return 0;}\n"), 0644); err != nil {
		panic(err)
	}
	cBin := filepath.Join(wsC, "solution")
	if out, err := exec.Command("/usr/bin/gcc", cSrc, "-o", cBin).CombinedOutput(); err != nil {
		panic(fmt.Sprintf("gcc build failed: %v %s", err, string(out)))
	}
	_ = os.Chmod(cBin, 0755)

	pyPass := filepath.Join(wsPy, "main.py")
	if err := os.WriteFile(pyPass, []byte("pass\n"), 0644); err != nil {
		panic(err)
	}

	qsSrc, err := os.ReadFile("/workspace/test/real_cases/01_quicksort.py")
	if err != nil {
		panic(err)
	}
	pyQs := filepath.Join(wsQs, "main.py")
	if err := os.WriteFile(pyQs, qsSrc, 0644); err != nil {
		panic(err)
	}

	csvFile, err := os.Create(filepath.Join(*outDir, "raw_internal.csv"))
	if err != nil {
		panic(err)
	}
	defer csvFile.Close()
	w := csv.NewWriter(csvFile)
	_ = w.Write([]string{"benchmark", "iter", "total_ms", "subphase1_ms", "subphase2_ms", "subphase3a_ms", "user_exec_ms", "subphase3b_ms", "mem_peak_mb", "maxrss_mb"})

	var summaries []Summary

	// 1. Native C
	natC := runNativeLatency("native_c", 10, 100, cBin, nil, w)
	natC.MemPeakMeanMB, natC.MemPeakMaxMB, natC.MaxRssMeanMB = runNativeCgroupMemory("native_c_mem", 10, 100, cBin, nil, w)
	summaries = append(summaries, natC)

	// 2. Native Python
	natPy := runNativeLatency("native_python_pass", 10, 100, "/usr/bin/python3", []string{"-c", "pass"}, w)
	natPy.MemPeakMeanMB, natPy.MemPeakMaxMB, natPy.MaxRssMeanMB = runNativeCgroupMemory("native_python_pass_mem", 10, 100, "/usr/bin/python3", []string{"-c", "pass"}, w)
	summaries = append(summaries, natPy)

	// 3. SIGE C compiled
	baseCfg := sandbox.Config{
		MemoryMB:      50,
		TimeoutSec:    constants.DefaultFallbackTimeoutSec,
		TmpLimitMB:    64,
		MaxFileSizeMB: 15,
		MaxOpenFiles:  256,
	}
	cCfg := baseCfg
	cCfg.Workspace = wsC
	summaries = append(summaries, runSigeBench("sige_c_compiled", 10, 100, cCfg, "/workspace/solution", nil, nil, w))

	// 4. SIGE Python pass
	pyCfg := baseCfg
	pyCfg.Workspace = wsPy
	summaries = append(summaries, runSigeBench("sige_python_pass", 10, 100, pyCfg, "/usr/bin/python3", []string{"/workspace/main.py"}, nil, w))

	// 5. SIGE Python Quicksort
	qsCfg := baseCfg
	qsCfg.Workspace = wsQs
	summaries = append(summaries, runSigeBench("sige_python_quicksort", 10, 100, qsCfg, "/usr/bin/python3", []string{"/workspace/main.py"}, nil, w))

	// 6. SIGE Stage 1 GCC compilation
	compCfg := sandbox.Config{
		Workspace:         wsCompile,
		WorkspaceWritable: true,
		MemoryMB:          constants.DefaultCompileMemoryMB,
		CPU:               fmt.Sprintf("%d%%", constants.DefaultCompileCPUPercent),
		TimeoutSec:        constants.DefaultCompileTimeoutSec,
		TmpLimitMB:        constants.DefaultCompileTmpLimitMB,
		MaxFileSizeMB:     constants.DefaultCompileMaxFileMB,
		MaxOpenFiles:      constants.DefaultCompileMaxOpenFiles,
	}
	compileOutBin := filepath.Join(wsCompile, "solution")
	summaries = append(summaries, runSigeBench("sige_c_compile_stage1", 10, 100, compCfg, "/usr/bin/gcc", []string{"-I/workspace", "/workspace/solution.c", "-o", "/workspace/solution"}, func() {
		_ = os.Remove(compileOutBin)
	}, w))

	w.Flush()

	jsonBytes, _ := json.MarshalIndent(summaries, "", "  ")
	_ = os.WriteFile(filepath.Join(*outDir, "summary_internal.json"), jsonBytes, 0644)
	fmt.Println(string(jsonBytes))
}
