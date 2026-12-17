package diagnostics

import (
	"fmt"
	"strings"
)

const (
	defaultMaxErrors   = 3
	defaultMaxWarnings = 3
)

// CleanSandboxPath remove o prefixo interno /workspace/ de caminhos reportados.
func CleanSandboxPath(p string) string {
	p = strings.TrimSpace(p)
	p = strings.TrimPrefix(p, "/workspace/")
	p = strings.TrimPrefix(p, "/workspace")
	p = strings.TrimPrefix(p, "./")
	return strings.TrimSpace(p)
}

// isUserPath verifica se um caminho pertence ao código do usuário dentro do sandbox.
func isUserPath(rawPath string) bool {
	p := strings.TrimSpace(rawPath)
	if p == "" {
		return false
	}
	if strings.HasPrefix(p, "<") || strings.Contains(p, "..") {
		return false
	}
	if strings.HasPrefix(p, "/") {
		return strings.HasPrefix(p, "/workspace/")
	}
	// Caminhos relativos simples sem prefixos de bibliotecas do sistema
	lower := strings.ToLower(p)
	if strings.Contains(lower, "libsanitizer") || strings.HasPrefix(lower, "usr/") || strings.HasPrefix(lower, "lib/") {
		return false
	}
	return true
}

// DeduplicateAndLimit remove diagnósticos duplicados e limita a quantidade de erros e avisos.
func DeduplicateAndLimit(diags []Diagnostic, maxErrors, maxWarnings int) []Diagnostic {
	if len(diags) == 0 {
		return nil
	}
	type key struct {
		file string
		line int
		code string
	}
	seen := make(map[key]bool, len(diags))
	out := make([]Diagnostic, 0, len(diags))
	errCount := 0
	warnCount := 0

	for _, d := range diags {
		k := key{file: d.File, line: d.Line, code: d.Code}
		if seen[k] {
			continue
		}
		if d.Severity == "warning" {
			if maxWarnings > 0 && warnCount >= maxWarnings {
				continue
			}
			warnCount++
		} else {
			if maxErrors > 0 && errCount >= maxErrors {
				continue
			}
			errCount++
		}
		seen[k] = true
		out = append(out, d)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// Analyze é o ponto de entrada principal do motor multi-linguagem de diagnósticos.
func Analyze(in Input) []Diagnostic {
	in.Locale = NormalizeLocale(in.Locale)
	lang := strings.ToLower(strings.TrimSpace(in.Language))
	isCompiled := lang == "c" || lang == "cpp" || lang == "c++"

	var diags []Diagnostic

	// 1. Falha de compilação (CE)
	if isCompiled && (in.Verdict == "CE" || in.ErrorType == "compilation_error") {
		src := in.CompileOutput
		if strings.TrimSpace(src) == "" {
			src = in.Stderr
		}
		diags = append(diags, analyzeCCPPCompile(in, src)...)
		if len(diags) == 0 {
			diags = append(diags, Diagnostic{
				Severity: "error",
				Category: CategorySyntax,
				Code:     "compilation_error",
				Message:  PickText(in.Locale, "Falha na compilação do código", "Code compilation failed"),
			})
		}
		return DeduplicateAndLimit(diags, defaultMaxErrors, defaultMaxWarnings)
	}

	// Extrai warnings de compilação (se houver) para compor o resultado
	if isCompiled && strings.TrimSpace(in.CompileOutput) != "" {
		for _, d := range analyzeCCPPCompile(in, in.CompileOutput) {
			if d.Severity == "warning" {
				diags = append(diags, d)
			}
		}
	}

	// 2. Sucesso ou Wrong Answer puro: apenas warnings de compilação (se houver)
	if in.Verdict == "AC" || in.Verdict == "WA" {
		return DeduplicateAndLimit(diags, defaultMaxErrors, defaultMaxWarnings)
	}

	// 3. Limites de recursos ou bloqueio de segurança
	if resDiag, ok := analyzeResourceOrSecurity(in); ok {
		diags = append(diags, resDiag)
		return DeduplicateAndLimit(diags, defaultMaxErrors, defaultMaxWarnings)
	}

	// 4. Erros de execução / memória por linguagem
	var runtimeDiags []Diagnostic
	switch lang {
	case "c", "cpp", "c++":
		runtimeDiags = analyzeCCPPExecution(in)
	case "python", "python3":
		runtimeDiags = analyzePython(in)
	case "bash", "sh":
		runtimeDiags = analyzeBash(in)
	}

	if len(runtimeDiags) > 0 {
		diags = append(diags, runtimeDiags...)
	} else if in.Verdict == "RE" || in.ErrorType == "failed" || in.ExitCode != 0 {
		diags = append(diags, analyzeSignalFallback(in))
	}

	return DeduplicateAndLimit(diags, defaultMaxErrors, defaultMaxWarnings)
}

func analyzeResourceOrSecurity(in Input) (Diagnostic, bool) {
	switch {
	case in.Verdict == "TLE" || in.ErrorType == "timeout":
		var pt, en string
		if in.LimitTimeoutSec > 0 {
			pt = fmt.Sprintf("Tempo limite excedido (%ds): verifique se há um laço infinito", in.LimitTimeoutSec)
			en = fmt.Sprintf("Time limit exceeded (%ds): check for an infinite loop", in.LimitTimeoutSec)
		} else {
			pt = "Tempo limite excedido: verifique se há um laço infinito"
			en = "Time limit exceeded: check for an infinite loop"
		}
		return Diagnostic{
			Severity: "error",
			Category: CategoryResource,
			Code:     "time_limit_exceeded",
			Message:  PickText(in.Locale, pt, en),
		}, true

	case in.Verdict == "MLE" || in.ErrorType == "oom":
		var pt, en string
		if in.LimitMemoryBytes > 0 {
			mb := in.LimitMemoryBytes / (1024 * 1024)
			pt = fmt.Sprintf("Limite de memória excedido (%dMB)", mb)
			en = fmt.Sprintf("Memory limit exceeded (%dMB)", mb)
		} else {
			pt = "Limite de memória excedido"
			en = "Memory limit exceeded"
		}
		return Diagnostic{
			Severity: "error",
			Category: CategoryMemory,
			Code:     "memory_limit_exceeded",
			Message:  PickText(in.Locale, pt, en),
		}, true

	case in.Verdict == "OLE" || in.ErrorType == "output_limit_exceeded" || in.ErrorType == "file_size_exceeded":
		return Diagnostic{
			Severity: "error",
			Category: CategoryResource,
			Code:     "output_limit_exceeded",
			Message:  PickText(in.Locale, "Limite de saída excedido: o programa imprimiu ou gravou dados demais", "Output limit exceeded: program printed or wrote too much data"),
		}, true

	case in.Verdict == "FO" || in.ErrorType == "forbidden_operation" || in.ErrorType == "seccomp_blocked" || in.ExitCode == 159:
		return Diagnostic{
			Severity: "error",
			Category: CategorySecurity,
			Code:     "forbidden_operation",
			Message:  PickText(in.Locale, "Operação bloqueada pelo sandbox por motivos de segurança", "Operation blocked by sandbox for security reasons"),
		}, true
	}
	return Diagnostic{}, false
}

func analyzeSignalFallback(in Input) Diagnostic {
	switch in.ExitCode {
	case 139:
		return Diagnostic{
			Severity: "error",
			Category: CategoryMemory,
			Code:     "segfault",
			Message:  PickText(in.Locale, "Acesso de memória indevido (ponteiro nulo, não inicializado ou índice fora do vetor)", "Invalid memory access (segmentation fault)"),
		}
	case 134:
		return Diagnostic{
			Severity: "error",
			Category: CategoryMemory,
			Code:     "aborted",
			Message:  PickText(in.Locale, "Programa abortado por erro crítico ou corrupção de memória", "Program aborted due to critical error or memory corruption"),
		}
	case 136:
		return Diagnostic{
			Severity: "error",
			Category: CategoryRuntime,
			Code:     "division_by_zero",
			Message:  PickText(in.Locale, "Divisão por zero na operação aritmética", "Division by zero in arithmetic operation"),
		}
	case 135:
		return Diagnostic{
			Severity: "error",
			Category: CategoryMemory,
			Code:     "bus_error",
			Message:  PickText(in.Locale, "Acesso de memória desalinhado ou inválido (SIGBUS)", "Misaligned or invalid memory access (SIGBUS)"),
		}
	default:
		return Diagnostic{
			Severity: "error",
			Category: CategoryRuntime,
			Code:     "runtime_error",
			Message:  PickText(in.Locale, fmt.Sprintf("Erro durante a execução (código de saída %d)", in.ExitCode), fmt.Sprintf("Runtime error (exit code %d)", in.ExitCode)),
		}
	}
}
