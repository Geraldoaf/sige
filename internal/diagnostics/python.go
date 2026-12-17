package diagnostics

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	rePyFrame        = regexp.MustCompile(`File "([^"]+)", line (\d+)`)
	rePyNameError    = regexp.MustCompile(`NameError:\s*name '([^']+)' is not defined`)
	rePyUnboundLocal = regexp.MustCompile(`UnboundLocalError:\s*(?:cannot access local variable|local variable) '([^']+)'`)
	rePyKeyError     = regexp.MustCompile(`KeyError:\s*(.+)`)
	rePyValueInt     = regexp.MustCompile(`ValueError:\s*invalid literal for int\(\) with base \d+:\s*(.+)`)
	rePyAttrError    = regexp.MustCompile(`AttributeError:\s*'([^']+)' object has no attribute '([^']+)'`)
	rePyModuleNotFnd = regexp.MustCompile(`(?:ModuleNotFoundError|ImportError):\s*No module named '([^']+)'`)
)

func analyzePython(in Input) []Diagnostic {
	stderr := strings.TrimSpace(in.Stderr)
	if stderr == "" {
		return nil
	}

	file, line := extractLastUserPyFrame(stderr)

	// Extrai a última linha não vazia como linha da exceção
	lines := strings.Split(stderr, "\n")
	excLine := ""
	for i := len(lines) - 1; i >= 0; i-- {
		t := strings.TrimSpace(lines[i])
		if t != "" {
			excLine = t
			break
		}
	}

	switch {
	case strings.HasPrefix(excLine, "IndentationError:") || strings.HasPrefix(excLine, "TabError:"):
		return []Diagnostic{{
			File: file, Line: line, Severity: "error", Category: CategorySyntax, Code: "indentation_error",
			Message: FormatMessage(in.Locale, line, "erro de indentação (verifique espaços e tabs alinhados)", "indentation error (check spaces/tabs alignment)"),
		}}

	case strings.HasPrefix(excLine, "SyntaxError:"):
		msg := strings.TrimSpace(strings.TrimPrefix(excLine, "SyntaxError:"))
		switch {
		case strings.Contains(msg, "expected ':'"):
			return []Diagnostic{{
				File: file, Line: line, Severity: "error", Category: CategorySyntax, Code: "missing_colon",
				Message: FormatMessage(in.Locale, line, "falta ':' no final da estrutura (if, for, def, while...)", "missing ':' at the end of statement"),
			}}
		case strings.Contains(msg, "was never closed"):
			return []Diagnostic{{
				File: file, Line: line, Severity: "error", Category: CategorySyntax, Code: "unclosed_delimiter",
				Message: FormatMessage(in.Locale, line, "parêntese, colchete ou chave aberto e não fechado", "unclosed parenthesis, bracket, or brace"),
			}}
		case strings.Contains(msg, "unterminated string literal"):
			return []Diagnostic{{
				File: file, Line: line, Severity: "error", Category: CategorySyntax, Code: "unterminated_string",
				Message: FormatMessage(in.Locale, line, "texto (aspas) aberto e não fechado", "unterminated string literal"),
			}}
		case strings.Contains(msg, "Maybe you meant '=='") || strings.Contains(msg, "cannot assign to"):
			return []Diagnostic{{
				File: file, Line: line, Severity: "error", Category: CategorySyntax, Code: "assignment_in_comparison",
				Message: FormatMessage(in.Locale, line, "uso de '=' em vez de '==' na comparação", "'=' used instead of '==' in comparison"),
			}}
		default:
			return []Diagnostic{{
				File: file, Line: line, Severity: "error", Category: CategorySyntax, Code: "syntax_error",
				Message: FormatMessage(in.Locale, line, fmt.Sprintf("erro de sintaxe (%s)", msg), fmt.Sprintf("syntax error (%s)", msg)),
			}}
		}

	case rePyNameError.MatchString(excLine):
		ident := rePyNameError.FindStringSubmatch(excLine)[1]
		return []Diagnostic{{
			File: file, Line: line, Severity: "error", Category: CategoryType, Code: "name_not_defined",
			Message: FormatMessage(in.Locale, line, fmt.Sprintf("'%s' não foi definido antes de ser usado", ident), fmt.Sprintf("'%s' is not defined", ident)),
		}}

	case rePyUnboundLocal.MatchString(excLine):
		ident := rePyUnboundLocal.FindStringSubmatch(excLine)[1]
		return []Diagnostic{{
			File: file, Line: line, Severity: "error", Category: CategoryRuntime, Code: "unbound_local",
			Message: FormatMessage(in.Locale, line, fmt.Sprintf("variável local '%s' usada antes de receber valor", ident), fmt.Sprintf("local variable '%s' referenced before assignment", ident)),
		}}

	case strings.HasPrefix(excLine, "IndexError:"):
		return []Diagnostic{{
			File: file, Line: line, Severity: "error", Category: CategoryRuntime, Code: "index_out_of_range",
			Message: FormatMessage(in.Locale, line, "acesso a posição inexistente da lista", "list index out of range"),
		}}

	case rePyKeyError.MatchString(excLine):
		key := rePyKeyError.FindStringSubmatch(excLine)[1]
		return []Diagnostic{{
			File: file, Line: line, Severity: "error", Category: CategoryRuntime, Code: "key_error",
			Message: FormatMessage(in.Locale, line, fmt.Sprintf("chave %s não existe no dicionário", key), fmt.Sprintf("key %s not found in dictionary", key)),
		}}

	case strings.HasPrefix(excLine, "TypeError:"):
		return []Diagnostic{{
			File: file, Line: line, Severity: "error", Category: CategoryType, Code: "type_error",
			Message: FormatMessage(in.Locale, line, "operação entre tipos incompatíveis", "operation between incompatible types"),
		}}

	case rePyValueInt.MatchString(excLine):
		val := rePyValueInt.FindStringSubmatch(excLine)[1]
		return []Diagnostic{{
			File: file, Line: line, Severity: "error", Category: CategoryRuntime, Code: "invalid_int_conversion",
			Message: FormatMessage(in.Locale, line, fmt.Sprintf("não foi possível converter %s para número inteiro", val), fmt.Sprintf("could not convert %s to integer", val)),
		}}

	case strings.HasPrefix(excLine, "ValueError:"):
		return []Diagnostic{{
			File: file, Line: line, Severity: "error", Category: CategoryRuntime, Code: "value_error",
			Message: FormatMessage(in.Locale, line, "valor inválido passado para a função/operação", "invalid value passed to function/operation"),
		}}

	case strings.HasPrefix(excLine, "ZeroDivisionError:"):
		return []Diagnostic{{
			File: file, Line: line, Severity: "error", Category: CategoryRuntime, Code: "division_by_zero",
			Message: FormatMessage(in.Locale, line, "divisão por zero", "division by zero"),
		}}

	case strings.HasPrefix(excLine, "EOFError:"):
		return []Diagnostic{{
			File: file, Line: line, Severity: "error", Category: CategoryRuntime, Code: "eof_error",
			Message: FormatMessage(in.Locale, line, "'input()' tentou ler dados, mas a entrada já terminou", "'input()' reached end of input (EOF)"),
		}}

	case strings.HasPrefix(excLine, "RecursionError:"):
		return []Diagnostic{{
			File: file, Line: line, Severity: "error", Category: CategoryMemory, Code: "recursion_error",
			Message: FormatMessage(in.Locale, line, "chamadas recursivas infinitas", "maximum recursion depth exceeded"),
		}}

	case rePyAttrError.MatchString(excLine):
		m := rePyAttrError.FindStringSubmatch(excLine)
		return []Diagnostic{{
			File: file, Line: line, Severity: "error", Category: CategoryType, Code: "attribute_error",
			Message: FormatMessage(in.Locale, line, fmt.Sprintf("tipo '%s' não possui o atributo/método '%s'", m[1], m[2]), fmt.Sprintf("'%s' object has no attribute '%s'", m[1], m[2])),
		}}

	case rePyModuleNotFnd.MatchString(excLine):
		mod := rePyModuleNotFnd.FindStringSubmatch(excLine)[1]
		return []Diagnostic{{
			File: file, Line: line, Severity: "error", Category: CategoryRuntime, Code: "module_not_found",
			Message: FormatMessage(in.Locale, line, fmt.Sprintf("módulo '%s' não encontrado", mod), fmt.Sprintf("module '%s' not found", mod)),
		}}

	case strings.HasPrefix(excLine, "FileNotFoundError:"):
		return []Diagnostic{{
			File: file, Line: line, Severity: "error", Category: CategoryRuntime, Code: "file_not_found",
			Message: FormatMessage(in.Locale, line, "arquivo solicitado não encontrado", "requested file not found"),
		}}

	case strings.HasPrefix(excLine, "MemoryError"):
		return []Diagnostic{{
			File: file, Line: line, Severity: "error", Category: CategoryMemory, Code: "memory_error",
			Message: FormatMessage(in.Locale, line, "limite de memória excedido no Python", "Python memory limit exceeded"),
		}}
	}

	return nil
}

func extractLastUserPyFrame(stderr string) (string, int) {
	matches := rePyFrame.FindAllStringSubmatch(stderr, -1)
	var file string
	var line int
	for _, m := range matches {
		rawPath := m[1]
		if !isUserPath(rawPath) {
			continue
		}
		file = CleanSandboxPath(rawPath)
		line, _ = strconv.Atoi(m[2])
	}
	return file, line
}
