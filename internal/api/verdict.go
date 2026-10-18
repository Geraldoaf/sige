package api

// Siglas canônicas dos vereditos da Tabela 5 do TCC:
// "Matriz formal de vereditos padronizados de juízes online implementada no SIGE"
const (
	VerdictAC  = "AC"  // Accepted (Sucesso Funcional)
	VerdictWA  = "WA"  // Wrong Answer (Erro Lógico)
	VerdictCE  = "CE"  // Compilation Error (Falha de Compilação)
	VerdictRE  = "RE"  // Runtime Error (Erro de Execução)
	VerdictTLE = "TLE" // Time Limit Exceeded (Limite de Tempo)
	VerdictMLE = "MLE" // Memory Limit Exceeded (Limite de Memória)
	VerdictOLE = "OLE" // Output Limit Exceeded (Limite de Saída)
	VerdictFO  = "FO"  // Forbidden Operation (Violação de Segurança - Seccomp/SIGSYS)
	VerdictIE  = "IE"  // Internal Error (Falha de Infraestrutura)
)

var verdictNames = map[string]string{
	VerdictAC:  "Accepted",
	VerdictWA:  "Wrong Answer",
	VerdictCE:  "Compilation Error",
	VerdictRE:  "Runtime Error",
	VerdictTLE: "Time Limit Exceeded",
	VerdictMLE: "Memory Limit Exceeded",
	VerdictOLE: "Output Limit Exceeded",
	VerdictFO:  "Forbidden Operation",
	VerdictIE:  "Internal Error",
}

var verdictClassifications = map[string]string{
	VerdictAC:  "Sucesso Funcional",
	VerdictWA:  "Erro Lógico",
	VerdictCE:  "Falha de Compilação",
	VerdictRE:  "Erro de Execução",
	VerdictTLE: "Limite de Tempo",
	VerdictMLE: "Limite de Memória",
	VerdictOLE: "Limite de Saída",
	VerdictFO:  "Violação de Segurança",
	VerdictIE:  "Falha de Infraestrutura",
}

// VerdictName retorna a nomenclatura formal do veredito (ex: "Accepted").
func VerdictName(v string) string {
	if name, ok := verdictNames[v]; ok {
		return name
	}
	return v
}

// VerdictClassification retorna a classificação formal do veredito (ex: "Sucesso Funcional").
func VerdictClassification(v string) string {
	if class, ok := verdictClassifications[v]; ok {
		return class
	}
	return v
}

// DetermineVerdict calcula a sigla canônica do veredito conforme a Tabela 5 do TCC.
func DetermineVerdict(result, errorType string, exec *GraderExecution) string {
	// 1. Falha de compilação (Estágio 1)
	if errorType == "compilation_error" || (exec != nil && exec.Status == "compilation_error") {
		return VerdictCE
	}

	// 2. Erro de gabarito (Wrong Answer)
	if errorType == "output_mismatch" {
		return VerdictWA
	}

	// 3. Limite de tempo (Time Limit Exceeded)
	if errorType == "timeout" || (exec != nil && exec.Status == "timeout") {
		return VerdictTLE
	}

	// 4. Limite de memória (Memory Limit Exceeded)
	if errorType == "oom" || (exec != nil && exec.Status == "oom") {
		return VerdictMLE
	}

	// 5. Limite de saída / arquivos (Output Limit Exceeded)
	if errorType == "output_limit_exceeded" || errorType == "file_size_exceeded" ||
		(exec != nil && (exec.Status == "output_limit_exceeded" || exec.Status == "file_size_exceeded")) {
		return VerdictOLE
	}

	// 6. Violação de segurança Seccomp (Forbidden Operation: SIGSYS / sinal 31 -> exit code 159)
	if errorType == "forbidden_operation" || errorType == "seccomp_blocked" ||
		(exec != nil && (exec.Status == "forbidden_operation" || exec.Status == "seccomp_blocked" || exec.ExitCode == 159)) {
		return VerdictFO
	}

	// 7. Erro interno de infraestrutura
	if errorType == "internal_error" || errorType == "at_capacity" || (exec != nil && exec.Status == "internal_error") {
		return VerdictIE
	}

	// 8. Sucesso Funcional (Accepted)
	if result == "PASS" || result == "completed" {
		return VerdictAC
	}

	// 9. Erro de Execução (Runtime Error: exceções, segfault, divisão por zero, etc.)
	return VerdictRE
}
