// Package i18n holds the languages of the interface and its texts.
package i18n

import (
	"fmt"
	"strings"
)

// Language is a language of the interface. The zero value counts as English.
type Language string

const (
	English             Language = "en"
	BrazilianPortuguese Language = "pt-BR"
)

// Parse returns the language named exactly "en" or "pt-BR".
func Parse(s string) (Language, error) {
	switch lang := Language(s); lang {
	case English, BrazilianPortuguese:
		return lang, nil
	}
	return "", fmt.Errorf("unknown language %q", s)
}

// FromEnv returns the language of the system. The first variable with a value
// decides, in the order the system itself gives them. Portuguese of any region
// gives BrazilianPortuguese, the only one available, and anything else English.
func FromEnv(getenv func(string) string) Language {
	for _, name := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if locale := getenv(name); locale != "" {
			return fromLocale(locale)
		}
	}
	return English
}

// fromLocale reads the language code of a locale such as "pt_BR.UTF-8". The
// code is compared whole, so a longer one that starts with "pt" does not match.
func fromLocale(locale string) Language {
	code := locale
	if end := strings.IndexAny(locale, "_-.@"); end >= 0 {
		code = locale[:end]
	}
	if strings.EqualFold(code, "pt") {
		return BrazilianPortuguese
	}
	return English
}

// Other returns the language to switch to from l.
func (l Language) Other() Language {
	if l == BrazilianPortuguese {
		return English
	}
	return BrazilianPortuguese
}
