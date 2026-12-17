package diagnostics

// Category representa a categoria semântica padronizada de um diagnóstico.
type Category string

const (
	CategorySyntax   Category = "syntax"
	CategoryType     Category = "type"
	CategoryMemory   Category = "memory"
	CategoryRuntime  Category = "runtime"
	CategoryResource Category = "resource"
	CategorySecurity Category = "security"
)

// Diagnostic representa uma mensagem de erro ou aviso simplificada e localizada.
type Diagnostic struct {
	File     string   `json:"file,omitempty"`
	Line     int      `json:"line,omitempty"`
	Column   int      `json:"column,omitempty"`
	Severity string   `json:"severity"`
	Category Category `json:"category"`
	Code     string   `json:"code"`
	Message  string   `json:"message"`
	Hint     string   `json:"hint,omitempty"`
}

// Input reúne os dados brutos de compilação/execução para análise.
type Input struct {
	Language         string
	Locale           string // "pt-BR" ou "en"
	Verdict          string // CE, RE, MLE, TLE, OLE, FO, WA, AC
	ErrorType        string
	ExitCode         int
	CompileOutput    string
	Stderr           string
	Files            map[string]string // Caminho relativo ("solution.c") -> código-fonte
	LimitTimeoutSec  int
	LimitMemoryBytes int64
}

// Analyzer define o contrato para analisadores de diagnóstico.
type Analyzer interface {
	Analyze(in Input) []Diagnostic
}
