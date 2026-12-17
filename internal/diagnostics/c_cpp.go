package diagnostics

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	reGCCDiag       = regexp.MustCompile(`^(?:/workspace/)?([^:\n]+):(\d+):(?:(\d+):)?\s*(fatal error|error|warning):\s*(.+)$`)
	reCompileTimout = regexp.MustCompile(`Compilation timed out after (\d+) seconds`)
	reLinkerMain    = regexp.MustCompile(`undefined reference to ['‘` + "`" + `]main['’` + "`" + `]`)
	reLinkerSym     = regexp.MustCompile(`undefined reference to ['‘` + "`" + `]([^'’` + "`" + `]+)['’` + "`" + `]`)

	reUndeclared      = regexp.MustCompile(`['‘` + "`" + `]([^'’` + "`" + `]+)['’` + "`" + `] (?:undeclared|was not declared in this scope)`)
	reClangUndeclared = regexp.MustCompile(`use of undeclared identifier ['‘` + "`" + `]([^'’` + "`" + `]+)['’` + "`" + `]`)
	reImplicitDecl    = regexp.MustCompile(`implicit declaration of function ['‘` + "`" + `]([^'’` + "`" + `]+)['’` + "`" + `]`)
	reMissingHeader   = regexp.MustCompile(`([^:\s]+): No such file or directory`)
	reTooFewArgs      = regexp.MustCompile(`too few arguments to function ['‘` + "`" + `]([^'’` + "`" + `]+)['’` + "`" + `]`)
	reTooManyArgs     = regexp.MustCompile(`too many arguments to function ['‘` + "`" + `]([^'’` + "`" + `]+)['’` + "`" + `]`)
	reRedefinition    = regexp.MustCompile(`(?:redefinition of|conflicting types for) ['‘` + "`" + `]([^'’` + "`" + `]+)['’` + "`" + `]`)
	reUnusedVar       = regexp.MustCompile(`unused variable ['‘` + "`" + `]([^'’` + "`" + `]+)['’` + "`" + `]`)
	reFormatMismatch  = regexp.MustCompile(`format ['‘` + "`" + `]([^'’` + "`" + `]+)['’` + "`" + `] expects argument of type`)
	reClosingDelim    = regexp.MustCompile(`expected ['‘` + "`" + `](\)|\}|\])['’` + "`" + `]`)

	reASanFrame   = regexp.MustCompile(`(?m)^\s*#\d+\s+0x[0-9a-fA-F]+\s+(?:in\s+.*?\s+)?([^\s:()]+):(\d+)(?::(\d+))?\s*$`)
	reGlibcAssert = regexp.MustCompile(`(?:/workspace/)?([^:\n]+):(\d+):.*Assertion ['‘` + "`" + `]([^'’` + "`" + `]+)['’` + "`" + `] failed`)
	reUBSanLine     = regexp.MustCompile(`^(?:/workspace/)?([^:\n]+):(\d+):(\d+):\s*runtime error:\s*(.+)$`)
)

func normalizeQuotes(s string) string {
	return strings.NewReplacer("‘", "'", "’", "'", "`", "'").Replace(s)
}

func analyzeCCPPCompile(in Input, raw string) []Diagnostic {
	if strings.TrimSpace(raw) == "" {
		return nil
	}

	if m := reCompileTimout.FindStringSubmatch(raw); m != nil {
		return []Diagnostic{{
			Severity: "error",
			Category: CategoryResource,
			Code:     "compile_timeout",
			Message:  PickText(in.Locale, fmt.Sprintf("Tempo limite de compilação excedido (%ss)", m[1]), fmt.Sprintf("Compilation timed out (%ss)", m[1])),
		}}
	}

	var out []Diagnostic
	lines := strings.Split(raw, "\n")
	for _, rawLine := range lines {
		lineText := strings.TrimSpace(rawLine)
		if lineText == "" {
			continue
		}

		if m := reGCCDiag.FindStringSubmatch(lineText); m != nil {
			rawFile := m[1]
			if !isUserPath(rawFile) {
				continue
			}
			file := CleanSandboxPath(rawFile)
			lineNum, _ := strconv.Atoi(m[2])
			colNum, _ := strconv.Atoi(m[3])
			sev := "error"
			if m[4] == "warning" {
				sev = "warning"
			}
			msg := strings.TrimSpace(m[5])

			diag := translateGCCMessage(in, file, lineNum, colNum, sev, msg)
			out = append(out, diag)
			continue
		}

		normLine := normalizeQuotes(lineText)
		if reLinkerMain.MatchString(normLine) {
			out = append(out, Diagnostic{
				Severity: "error",
				Category: CategorySyntax,
				Code:     "missing_main",
				Message:  PickText(in.Locale, "Falta a função principal 'main'", "Missing 'main' entry function"),
			})
			continue
		}

		if m := reLinkerSym.FindStringSubmatch(normLine); m != nil {
			sym := m[1]
			out = append(out, Diagnostic{
				Severity: "error",
				Category: CategoryType,
				Code:     "undefined_reference",
				Message:  PickText(in.Locale, fmt.Sprintf("Referência indefinida para '%s'", sym), fmt.Sprintf("Undefined reference to '%s'", sym)),
			})
		}
	}

	return out
}

func translateGCCMessage(in Input, file string, line, col int, sev, msg string) Diagnostic {
	msg = normalizeQuotes(msg)
	switch {
	case strings.Contains(msg, "expected ';' before") ||
		strings.Contains(msg, "expected ',' or ';' before") ||
		strings.Contains(msg, "expected ';' at end") ||
		strings.Contains(msg, "expected ';' after"):
		adjLine := adjustMissingSemicolonLine(in.Files, file, line, col)
		return Diagnostic{
			File:     file,
			Line:     adjLine,
			Column:   col,
			Severity: sev,
			Category: CategorySyntax,
			Code:     "missing_semicolon",
			Message:  FormatMessage(in.Locale, adjLine, "falta um ';'", "missing ';'"),
		}

	case strings.Contains(msg, "expected declaration or statement at end of input"):
		return Diagnostic{
			File:     file,
			Line:     line,
			Column:   col,
			Severity: sev,
			Category: CategorySyntax,
			Code:     "missing_closing_brace",
			Message:  FormatMessage(in.Locale, line, "falta fechar alguma chave '}'", "missing closing brace '}'"),
		}

	case reClosingDelim.MatchString(msg):
		tok := reClosingDelim.FindStringSubmatch(msg)[1]
		return Diagnostic{
			File:     file,
			Line:     line,
			Column:   col,
			Severity: sev,
			Category: CategorySyntax,
			Code:     "missing_closing_delimiter",
			Message:  FormatMessage(in.Locale, line, fmt.Sprintf("falta fechar '%s'", tok), fmt.Sprintf("missing closing '%s'", tok)),
		}

	case reUndeclared.MatchString(msg):
		ident := reUndeclared.FindStringSubmatch(msg)[1]
		return Diagnostic{
			File:     file,
			Line:     line,
			Column:   col,
			Severity: sev,
			Category: CategoryType,
			Code:     "undeclared_identifier",
			Message:  FormatMessage(in.Locale, line, fmt.Sprintf("'%s' não foi declarado", ident), fmt.Sprintf("'%s' was not declared", ident)),
		}

	case reClangUndeclared.MatchString(msg):
		ident := reClangUndeclared.FindStringSubmatch(msg)[1]
		return Diagnostic{
			File:     file,
			Line:     line,
			Column:   col,
			Severity: sev,
			Category: CategoryType,
			Code:     "undeclared_identifier",
			Message:  FormatMessage(in.Locale, line, fmt.Sprintf("'%s' não foi declarado", ident), fmt.Sprintf("'%s' was not declared", ident)),
		}

	case reImplicitDecl.MatchString(msg):
		fn := reImplicitDecl.FindStringSubmatch(msg)[1]
		return Diagnostic{
			File:     file,
			Line:     line,
			Column:   col,
			Severity: sev,
			Category: CategoryType,
			Code:     "implicit_function_declaration",
			Message:  FormatMessage(in.Locale, line, fmt.Sprintf("função '%s' usada sem declaração prévia (verifique o #include)", fn), fmt.Sprintf("function '%s' used without prior declaration (check #include)", fn)),
		}

	case reMissingHeader.MatchString(msg):
		hdr := reMissingHeader.FindStringSubmatch(msg)[1]
		return Diagnostic{
			File:     file,
			Line:     line,
			Column:   col,
			Severity: sev,
			Category: CategorySyntax,
			Code:     "missing_header",
			Message:  FormatMessage(in.Locale, line, fmt.Sprintf("arquivo/biblioteca '%s' não encontrado", hdr), fmt.Sprintf("header/file '%s' not found", hdr)),
		}

	case reTooFewArgs.MatchString(msg):
		fn := reTooFewArgs.FindStringSubmatch(msg)[1]
		return Diagnostic{
			File:     file,
			Line:     line,
			Column:   col,
			Severity: sev,
			Category: CategoryType,
			Code:     "too_few_arguments",
			Message:  FormatMessage(in.Locale, line, fmt.Sprintf("faltam argumentos na chamada de '%s'", fn), fmt.Sprintf("too few arguments in call to '%s'", fn)),
		}

	case reTooManyArgs.MatchString(msg):
		fn := reTooManyArgs.FindStringSubmatch(msg)[1]
		return Diagnostic{
			File:     file,
			Line:     line,
			Column:   col,
			Severity: sev,
			Category: CategoryType,
			Code:     "too_many_arguments",
			Message:  FormatMessage(in.Locale, line, fmt.Sprintf("argumentos em excesso na chamada de '%s'", fn), fmt.Sprintf("too many arguments in call to '%s'", fn)),
		}

	case strings.Contains(msg, "incompatible types") ||
		strings.Contains(msg, "cannot convert") ||
		strings.Contains(msg, "invalid operands to binary") ||
		strings.Contains(msg, "assignment to expression with array type"):
		return Diagnostic{
			File:     file,
			Line:     line,
			Column:   col,
			Severity: sev,
			Category: CategoryType,
			Code:     "incompatible_types",
			Message:  FormatMessage(in.Locale, line, "tipos incompatíveis na atribuição ou operação", "incompatible types in assignment or operation"),
		}

	case reRedefinition.MatchString(msg):
		ident := reRedefinition.FindStringSubmatch(msg)[1]
		return Diagnostic{
			File:     file,
			Line:     line,
			Column:   col,
			Severity: sev,
			Category: CategoryType,
			Code:     "redefinition",
			Message:  FormatMessage(in.Locale, line, fmt.Sprintf("'%s' já foi declarado anteriormente", ident), fmt.Sprintf("'%s' was already declared", ident)),
		}

	case strings.Contains(msg, "lvalue required as left operand of assignment"):
		return Diagnostic{
			File:     file,
			Line:     line,
			Column:   col,
			Severity: sev,
			Category: CategorySyntax,
			Code:     "lvalue_required",
			Message:  FormatMessage(in.Locale, line, "o lado esquerdo da atribuição precisa ser uma variável válida", "left operand of assignment must be a modifiable variable"),
		}

	case reUnusedVar.MatchString(msg):
		ident := reUnusedVar.FindStringSubmatch(msg)[1]
		return Diagnostic{
			File:     file,
			Line:     line,
			Column:   col,
			Severity: sev,
			Category: CategorySyntax,
			Code:     "unused_variable",
			Message:  FormatMessage(in.Locale, line, fmt.Sprintf("variável '%s' declarada, mas não utilizada", ident), fmt.Sprintf("variable '%s' declared but unused", ident)),
		}

	case strings.Contains(msg, "control reaches end of non-void function"):
		return Diagnostic{
			File:     file,
			Line:     line,
			Column:   col,
			Severity: sev,
			Category: CategoryType,
			Code:     "missing_return",
			Message:  FormatMessage(in.Locale, line, "função não-void pode terminar sem comando 'return'", "non-void function may reach end without 'return'"),
		}

	case reFormatMismatch.MatchString(msg):
		spec := reFormatMismatch.FindStringSubmatch(msg)[1]
		return Diagnostic{
			File:     file,
			Line:     line,
			Column:   col,
			Severity: sev,
			Category: CategoryType,
			Code:     "format_mismatch",
			Message:  FormatMessage(in.Locale, line, fmt.Sprintf("especificador '%s' não corresponde ao tipo do argumento", spec), fmt.Sprintf("format specifier '%s' does not match argument type", spec)),
		}

	default:
		return Diagnostic{
			File:     file,
			Line:     line,
			Column:   col,
			Severity: sev,
			Category: CategorySyntax,
			Code:     "compiler_diagnostic",
			Message:  FormatMessage(in.Locale, line, msg, msg),
		}
	}
}

// adjustMissingSemicolonLine tenta localizar a linha anterior quando o GCC só percebe a falta de ';' no token seguinte.
func adjustMissingSemicolonLine(files map[string]string, file string, line, col int) int {
	if len(files) == 0 || line < 2 {
		return line
	}
	src, ok := files[file]
	if !ok || src == "" {
		return line
	}
	lines := strings.Split(src, "\n")
	if line-1 < len(lines) && col > 1 {
		cur := lines[line-1]
		if col-1 <= len(cur) && strings.TrimSpace(cur[:col-1]) != "" {
			return line
		}
	}
	for prev := line - 1; prev >= 1; prev-- {
		if prev-1 >= len(lines) {
			continue
		}
		l := lines[prev-1]
		if idx := strings.Index(l, "//"); idx >= 0 {
			l = l[:idx]
		}
		trimmed := strings.TrimSpace(l)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || (strings.HasPrefix(trimmed, "/*") && strings.HasSuffix(trimmed, "*/")) {
			continue
		}
		last := trimmed[len(trimmed)-1]
		if last != ';' && last != '{' && last != '}' && last != ',' && last != ':' {
			return prev
		}
		break
	}
	return line
}

func analyzeCCPPExecution(in Input) []Diagnostic {
	stderr := in.Stderr
	if strings.TrimSpace(stderr) == "" {
		return nil
	}

	// 1. UBSan (formato "<arquivo>:<linha>:<col>: runtime error: ...")
	for _, rawLine := range strings.Split(stderr, "\n") {
		if m := reUBSanLine.FindStringSubmatch(strings.TrimSpace(rawLine)); m != nil && isUserPath(m[1]) {
			file := CleanSandboxPath(m[1])
			lineNum, _ := strconv.Atoi(m[2])
			colNum, _ := strconv.Atoi(m[3])
			detail := m[4]
			switch {
			case strings.Contains(detail, "division by zero"):
				return []Diagnostic{{
					File: file, Line: lineNum, Column: colNum, Severity: "error", Category: CategoryRuntime,
					Code: "division_by_zero", Message: FormatMessage(in.Locale, lineNum, "divisão por zero", "division by zero"),
				}}
			case strings.Contains(detail, "signed integer overflow"):
				return []Diagnostic{{
					File: file, Line: lineNum, Column: colNum, Severity: "error", Category: CategoryRuntime,
					Code: "integer_overflow", Message: FormatMessage(in.Locale, lineNum, "estouro de inteiro (overflow)", "signed integer overflow"),
				}}
			case strings.Contains(detail, "out of bounds"):
				return []Diagnostic{{
					File: file, Line: lineNum, Column: colNum, Severity: "error", Category: CategoryMemory,
					Code: "out_of_bounds", Message: FormatMessage(in.Locale, lineNum, "acesso fora dos limites do vetor", "array index out of bounds"),
				}}
			}
		}
	}

	// 2. ASan / LSan
	if strings.Contains(stderr, "AddressSanitizer") || strings.Contains(stderr, "LeakSanitizer") {
		file, line, col := extractFirstUserASanFrame(stderr)
		switch {
		case strings.Contains(stderr, "attempting double-free"):
			return []Diagnostic{{
				File: file, Line: line, Column: col, Severity: "error", Category: CategoryMemory,
				Code: "double_free", Message: FormatMessage(in.Locale, line, "'free' usado 2 vezes no mesmo ponteiro", "'free' called twice on the same pointer"),
			}}
		case strings.Contains(stderr, "attempting free on address which was not malloc"):
			return []Diagnostic{{
				File: file, Line: line, Column: col, Severity: "error", Category: CategoryMemory,
				Code: "invalid_free", Message: FormatMessage(in.Locale, line, "'free' chamado em ponteiro inválido (não alocado dinamicamente)", "'free' called on an invalid pointer"),
			}}
		case strings.Contains(stderr, "heap-use-after-free"):
			return []Diagnostic{{
				File: file, Line: line, Column: col, Severity: "error", Category: CategoryMemory,
				Code: "use_after_free", Message: FormatMessage(in.Locale, line, "acesso a memória que já foi liberada com 'free'", "use of memory after 'free'"),
			}}
		case strings.Contains(stderr, "stack-use-after-return") || strings.Contains(stderr, "stack-use-after-scope"):
			return []Diagnostic{{
				File: file, Line: line, Column: col, Severity: "error", Category: CategoryMemory,
				Code: "stack_use_after_scope", Message: FormatMessage(in.Locale, line, "acesso a variável local fora de escopo", "use of local variable after scope exit"),
			}}
		case strings.Contains(stderr, "heap-buffer-overflow") || strings.Contains(stderr, "stack-buffer-overflow") || strings.Contains(stderr, "global-buffer-overflow"):
			return []Diagnostic{{
				File: file, Line: line, Column: col, Severity: "error", Category: CategoryMemory,
				Code: "buffer_overflow", Message: FormatMessage(in.Locale, line, "acesso de memória indevido (fora dos limites do vetor/buffer)", "out-of-bounds memory access (buffer overflow)"),
			}}
		case strings.Contains(stderr, "AddressSanitizer: stack-overflow"):
			return []Diagnostic{{
				File: file, Line: line, Column: col, Severity: "error", Category: CategoryMemory,
				Code: "stack_overflow", Message: FormatMessage(in.Locale, line, "estouro de pilha (recursão infinita ou vetor local muito grande)", "stack overflow (infinite recursion or huge local array)"),
			}}
		case strings.Contains(stderr, "AddressSanitizer: SEGV"):
			return []Diagnostic{{
				File: file, Line: line, Column: col, Severity: "error", Category: CategoryMemory,
				Code: "segfault", Message: FormatMessage(in.Locale, line, "acesso de memória indevido (ponteiro nulo ou inválido)", "invalid memory access (null or invalid pointer)"),
			}}
		case strings.Contains(stderr, "AddressSanitizer: FPE"):
			return []Diagnostic{{
				File: file, Line: line, Column: col, Severity: "error", Category: CategoryRuntime,
				Code: "division_by_zero", Message: FormatMessage(in.Locale, line, "divisão por zero na operação aritmética", "division by zero in arithmetic operation"),
			}}
		case strings.Contains(stderr, "LeakSanitizer: detected memory leaks"):
			return []Diagnostic{{
				File: file, Line: line, Column: col, Severity: "error", Category: CategoryMemory,
				Code: "memory_leak", Message: FormatMessage(in.Locale, line, "memória alocada com 'malloc'/'new' não foi liberada", "allocated memory was not freed"),
			}}
		}
	}

	// 3. Mensagens da glibc / libstdc++ (sem ASan)
	switch {
	case strings.Contains(stderr, "double free detected") || strings.Contains(stderr, "double free or corruption"):
		return []Diagnostic{{
			Severity: "error", Category: CategoryMemory, Code: "double_free",
			Message: PickText(in.Locale, "'free' usado 2 vezes (memória corrompida)", "'free' called twice (memory corruption)"),
		}}
	case strings.Contains(stderr, "munmap_chunk(): invalid pointer") || strings.Contains(stderr, "free(): invalid pointer") || strings.Contains(stderr, "free(): invalid size"):
		return []Diagnostic{{
			Severity: "error", Category: CategoryMemory, Code: "invalid_free",
			Message: PickText(in.Locale, "'free' chamado em ponteiro inválido (não alocado com malloc)", "'free' called on an invalid pointer"),
		}}
	case strings.Contains(stderr, "corrupted top size") || strings.Contains(stderr, "corrupted size vs. prev_size") || strings.Contains(stderr, "malloc(): memory corruption"):
		return []Diagnostic{{
			Severity: "error", Category: CategoryMemory, Code: "heap_corruption",
			Message: PickText(in.Locale, "corrupção de memória heap (escrita fora dos limites)", "heap memory corruption (out-of-bounds write)"),
		}}
	case strings.Contains(stderr, "stack smashing detected"):
		return []Diagnostic{{
			Severity: "error", Category: CategoryMemory, Code: "stack_buffer_overflow",
			Message: PickText(in.Locale, "escrita fora dos limites de variável local (estouro de pilha)", "out-of-bounds write to local variable (stack smashing)"),
		}}
	case reGlibcAssert.MatchString(normalizeQuotes(stderr)):
		m := reGlibcAssert.FindStringSubmatch(normalizeQuotes(stderr))
		file := CleanSandboxPath(m[1])
		lineNum, _ := strconv.Atoi(m[2])
		return []Diagnostic{{
			File: file, Line: lineNum, Severity: "error", Category: CategoryRuntime, Code: "assertion_failed",
			Message: FormatMessage(in.Locale, lineNum, fmt.Sprintf("asserção '%s' falhou", m[3]), fmt.Sprintf("assertion '%s' failed", m[3])),
		}}
	case strings.Contains(stderr, "std::out_of_range"):
		return []Diagnostic{{
			Severity: "error", Category: CategoryRuntime, Code: "out_of_range",
			Message: PickText(in.Locale, "acesso fora dos limites em container C++ (std::out_of_range)", "out-of-bounds access in C++ container (std::out_of_range)"),
		}}
	case strings.Contains(stderr, "std::bad_alloc"):
		return []Diagnostic{{
			Severity: "error", Category: CategoryMemory, Code: "bad_alloc",
			Message: PickText(in.Locale, "falha ao alocar memória (std::bad_alloc)", "memory allocation failed (std::bad_alloc)"),
		}}
	}

	return nil
}

func extractFirstUserASanFrame(stderr string) (string, int, int) {
	matches := reASanFrame.FindAllStringSubmatch(stderr, -1)
	for _, m := range matches {
		rawPath := m[1]
		if !isUserPath(rawPath) {
			continue
		}
		lineNum, _ := strconv.Atoi(m[2])
		colNum, _ := strconv.Atoi(m[3])
		return CleanSandboxPath(rawPath), lineNum, colNum
	}
	return "", 0, 0
}
