package sandbox

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode"
)

// CompileFlags suporta deserialização flexível a partir de um array JSON ([]string) ou de uma string única com flags separadas por espaço.
type CompileFlags []string

func (c *CompileFlags) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*c = nil
		return nil
	}
	var list []string
	if err := json.Unmarshal(data, &list); err == nil {
		*c = list
		return nil
	}
	var str string
	if err := json.Unmarshal(data, &str); err == nil {
		*c = ParseFlagsString(str)
		return nil
	}
	return errors.New("must be a string or an array of strings")
}

// ParseFlagsString divide uma string de flags em tokens respeitando aspas simples e duplas.
func ParseFlagsString(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	var flags []string
	var current strings.Builder
	inQuote := false
	var quoteChar rune

	for _, r := range s {
		switch {
		case inQuote:
			if r == quoteChar {
				inQuote = false
			} else {
				current.WriteRune(r)
			}
		case r == '\'' || r == '"':
			inQuote = true
			quoteChar = r
		case unicode.IsSpace(r):
			if current.Len() > 0 {
				flags = append(flags, current.String())
				current.Reset()
			}
		default:
			current.WriteRune(r)
		}
	}
	if current.Len() > 0 {
		flags = append(flags, current.String())
	}
	return flags
}

// ValidateCompileFlags valida as flags de compilação fornecidas para linguagens compiladas.
func ValidateCompileFlags(language string, flags []string) error {
	if len(flags) == 0 {
		return nil
	}
	lang := strings.ToLower(strings.TrimSpace(language))
	if lang != "c" && lang != "cpp" && lang != "c++" {
		return errors.New("Field 'compile_flags' is only supported for compiled languages (c, cpp)")
	}
	if len(flags) > 50 {
		return errors.New("Too many flags in 'compile_flags': maximum allowed is 50")
	}
	for i, f := range flags {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}
		if len(f) > 255 {
			return fmt.Errorf("Flag in 'compile_flags[%d]' is too long: maximum allowed is 255 bytes", i)
		}
		if strings.ContainsAny(f, "\x00\n\r") {
			return fmt.Errorf("Flag in 'compile_flags[%d]' contains invalid control characters", i)
		}
		if !strings.HasPrefix(f, "-") || f == "-" || f == "--" {
			return fmt.Errorf("Flag in 'compile_flags[%d]' ('%s') is invalid: flags must start with '-'", i, f)
		}
		// Não permite sobrescrever binário de saída (-o, --output)
		if f == "-o" || strings.HasPrefix(f, "--output") || strings.HasPrefix(f, "-o=") || (len(f) > 2 && f[0] == '-' && f[1] == 'o') {
			return errors.New("Field 'compile_flags' cannot override output binary (-o, --output)")
		}
		// Não permite flags que impedem a geração do executável final
		if f == "-c" || f == "-S" || f == "-E" || strings.HasPrefix(f, "-c=") || strings.HasPrefix(f, "-S=") || strings.HasPrefix(f, "-E=") {
			return fmt.Errorf("Field 'compile_flags' cannot include '%s' (compilation must produce an executable binary)", f)
		}
		// Bloqueia flags perigosas do GCC/G++: plugins, specs, wrappers, inclusão forçada,
		// arquivos de despejo/dependências e prefixos de repasse a ferramentas subjacentes (-Wp, -Wa, -Wl, -X*)
		if strings.HasPrefix(f, "-fplugin") || strings.HasPrefix(f, "-fprofile") || strings.HasPrefix(f, "-fdump") ||
			strings.HasPrefix(f, "-specs") || strings.HasPrefix(f, "--") ||
			f == "-wrapper" || strings.HasPrefix(f, "-wrapper=") ||
			f == "-B" || strings.HasPrefix(f, "-B") ||
			f == "-include" || strings.HasPrefix(f, "-include=") ||
			f == "-imacros" || strings.HasPrefix(f, "-imacros=") ||
			f == "-M" || f == "-MM" || strings.HasPrefix(f, "-M") ||
			strings.HasPrefix(f, "-save-temps") || strings.HasPrefix(f, "-dumpbase") || strings.HasPrefix(f, "-dumpdir") ||
			f == "-Xlinker" || f == "-Xpreprocessor" || f == "-Xassembler" ||
			strings.HasPrefix(f, "-Wp,") || strings.HasPrefix(f, "-Wa,") || strings.HasPrefix(f, "-Wl,") {
			return fmt.Errorf("Field 'compile_flags' contains restricted compiler option '%s'", f)
		}
	}
	return nil
}

// ValidateAutoSanitize valida se auto_sanitize foi solicitado apenas para linguagens compiladas (c, cpp).
func ValidateAutoSanitize(language string, autoSanitize bool) error {
	if !autoSanitize {
		return nil
	}
	lang := strings.ToLower(strings.TrimSpace(language))
	if lang != "c" && lang != "cpp" && lang != "c++" {
		return errors.New("Field 'auto_sanitize' is only supported for compiled languages (c, cpp)")
	}
	return nil
}

// HasAddressSanitizer verifica se alguma flag ativa o AddressSanitizer (-fsanitize=address).
func HasAddressSanitizer(flags []string) bool {
	for _, f := range flags {
		trimmed := strings.TrimSpace(f)
		if trimmed == "-fsanitize=address" ||
			strings.HasPrefix(trimmed, "-fsanitize=address,") ||
			strings.HasSuffix(trimmed, ",address") ||
			strings.Contains(trimmed, ",address,") {
			return true
		}
	}
	return false
}

// EnsureAsanDebugFlags injeta -fsanitize=address (quando autoSanitize=true) e garante -g e -fno-omit-frame-pointer.
func EnsureAsanDebugFlags(flags []string, autoSanitize bool) []string {
	out := make([]string, 0, len(flags)+3)
	for _, f := range flags {
		if trimmed := strings.TrimSpace(f); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	if autoSanitize && !HasAddressSanitizer(out) {
		out = append(out, "-fsanitize=address")
	}
	if HasAddressSanitizer(out) {
		hasDebug := false
		hasFramePtr := false
		for _, f := range out {
			if (f == "-g" || f == "-g1" || f == "-g2" || f == "-g3" || f == "-ggdb" || strings.HasPrefix(f, "-gdwarf")) && f != "-g0" {
				hasDebug = true
			}
			if f == "-fno-omit-frame-pointer" || f == "-fomit-frame-pointer" {
				hasFramePtr = true
			}
		}
		if !hasDebug {
			out = append(out, "-g")
		}
		if !hasFramePtr {
			out = append(out, "-fno-omit-frame-pointer")
		}
	}
	return out
}
