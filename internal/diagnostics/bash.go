package diagnostics

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	reBashLine        = regexp.MustCompile(`^(?:/workspace/)?([^:\n]+): line (\d+):\s*(.+)$`)
	reBashCmdNotFound = regexp.MustCompile(`^([^:]+):\s*command not found`)
	reBashUnboundVar  = regexp.MustCompile(`^([^:]+):\s*unbound variable`)
)

func analyzeBash(in Input) []Diagnostic {
	stderr := strings.TrimSpace(in.Stderr)
	if stderr == "" {
		return nil
	}

	for _, rawLine := range strings.Split(stderr, "\n") {
		lineText := strings.TrimSpace(rawLine)
		m := reBashLine.FindStringSubmatch(lineText)
		if m == nil || !isUserPath(m[1]) {
			continue
		}
		file := CleanSandboxPath(m[1])
		lineNum, _ := strconv.Atoi(m[2])
		msg := strings.TrimSpace(m[3])

		switch {
		case reBashCmdNotFound.MatchString(msg):
			cmd := strings.TrimSpace(reBashCmdNotFound.FindStringSubmatch(msg)[1])
			return []Diagnostic{{
				File: file, Line: lineNum, Severity: "error", Category: CategoryRuntime, Code: "command_not_found",
				Message: FormatMessage(in.Locale, lineNum, fmt.Sprintf("comando '%s' não encontrado", cmd), fmt.Sprintf("command '%s' not found", cmd)),
			}}
		case strings.Contains(msg, "syntax error near unexpected token") || strings.Contains(msg, "unexpected end of file"):
			return []Diagnostic{{
				File: file, Line: lineNum, Severity: "error", Category: CategorySyntax, Code: "syntax_error",
				Message: FormatMessage(in.Locale, lineNum, "erro de sintaxe no script (verifique fechamento de if/fi, do/done ou aspas)", "script syntax error (check if/fi, do/done, or quotes)"),
			}}
		case reBashUnboundVar.MatchString(msg):
			v := strings.TrimSpace(reBashUnboundVar.FindStringSubmatch(msg)[1])
			return []Diagnostic{{
				File: file, Line: lineNum, Severity: "error", Category: CategoryRuntime, Code: "unbound_variable",
				Message: FormatMessage(in.Locale, lineNum, fmt.Sprintf("variável '%s' não definida", v), fmt.Sprintf("unbound variable '%s'", v)),
			}}
		case strings.Contains(msg, "division by 0"):
			return []Diagnostic{{
				File: file, Line: lineNum, Severity: "error", Category: CategoryRuntime, Code: "division_by_zero",
				Message: FormatMessage(in.Locale, lineNum, "divisão por zero", "division by zero"),
			}}
		case strings.Contains(msg, "Permission denied"):
			return []Diagnostic{{
				File: file, Line: lineNum, Severity: "error", Category: CategorySecurity, Code: "permission_denied",
				Message: FormatMessage(in.Locale, lineNum, "permissão negada ao executar ou acessar arquivo", "permission denied"),
			}}
		}
	}

	return nil
}
