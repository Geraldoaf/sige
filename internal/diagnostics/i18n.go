package diagnostics

import (
	"fmt"
	"strings"
	"unicode"
)

const (
	LocalePTBR = "pt-BR"
	LocaleEN   = "en"
)

// NormalizeLocale normaliza o idioma para "pt-BR" ou "en".
func NormalizeLocale(locale string) string {
	trimmed := strings.ToLower(strings.TrimSpace(locale))
	if strings.HasPrefix(trimmed, "en") {
		return LocaleEN
	}
	return LocalePTBR
}

// PickText escolhe entre texto em português ou inglês conforme o locale.
func PickText(locale, ptText, enText string) string {
	if NormalizeLocale(locale) == LocaleEN {
		return enText
	}
	return ptText
}

// FormatMessage formata a mensagem final com prefixo de linha quando line > 0.
func FormatMessage(locale string, line int, ptBody, enBody string) string {
	body := PickText(locale, ptBody, enBody)
	if line > 0 {
		if NormalizeLocale(locale) == LocaleEN {
			return fmt.Sprintf("Line %d: %s", line, body)
		}
		return fmt.Sprintf("Linha %d: %s", line, body)
	}
	return upperFirst(body)
}

func upperFirst(s string) string {
	if s == "" {
		return ""
	}
	runes := []rune(s)
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}
