package i18n

import (
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Language
		wantErr bool
	}{
		{name: "english", input: "en", want: English},
		{name: "brazilian portuguese", input: "pt-BR", want: BrazilianPortuguese},
		{name: "lowercase region", input: "pt-br", wantErr: true},
		{name: "no region", input: "pt", wantErr: true},
		{name: "underscore", input: "pt_BR", wantErr: true},
		{name: "unsupported language", input: "fr", wantErr: true},
		{name: "empty", input: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.input)
			if got != tt.want {
				t.Errorf("Parse(%q) = %q, want %q", tt.input, got, tt.want)
			}
			if (err != nil) != tt.wantErr {
				t.Fatalf("Parse(%q) error = %v, want error %t", tt.input, err, tt.wantErr)
			}
			if err != nil && !strings.Contains(err.Error(), `"`+tt.input+`"`) {
				t.Errorf("Parse(%q) error = %q, want it to quote the input", tt.input, err)
			}
		})
	}
}

func TestFromEnv(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want Language
	}{
		{name: "brazilian portuguese", env: map[string]string{"LANG": "pt_BR.UTF-8"}, want: BrazilianPortuguese},
		{name: "portuguese without region", env: map[string]string{"LANG": "pt"}, want: BrazilianPortuguese},
		{name: "portuguese of portugal", env: map[string]string{"LANG": "pt_PT.UTF-8"}, want: BrazilianPortuguese},
		{name: "portuguese with modifier", env: map[string]string{"LANG": "pt_BR@euro"}, want: BrazilianPortuguese},
		{name: "portuguese with encoding only", env: map[string]string{"LANG": "pt.UTF-8"}, want: BrazilianPortuguese},
		{name: "portuguese with hyphen", env: map[string]string{"LANG": "pt-BR"}, want: BrazilianPortuguese},
		{name: "uppercase portuguese", env: map[string]string{"LANG": "PT_BR.UTF-8"}, want: BrazilianPortuguese},
		{name: "LC_ALL wins over LANG", env: map[string]string{"LC_ALL": "fr_FR.UTF-8", "LANG": "pt_BR.UTF-8"}, want: English},
		{name: "LC_ALL wins over LC_MESSAGES", env: map[string]string{"LC_ALL": "pt_BR.UTF-8", "LC_MESSAGES": "en_US.UTF-8"}, want: BrazilianPortuguese},
		{name: "empty LC_ALL is skipped", env: map[string]string{"LC_ALL": "", "LANG": "pt_BR.UTF-8"}, want: BrazilianPortuguese},
		{name: "LC_MESSAGES wins over LANG", env: map[string]string{"LC_MESSAGES": "pt_BR.UTF-8", "LANG": "en_US.UTF-8"}, want: BrazilianPortuguese},
		{name: "C", env: map[string]string{"LANG": "C"}, want: English},
		{name: "POSIX", env: map[string]string{"LANG": "POSIX"}, want: English},
		{name: "C with encoding", env: map[string]string{"LANG": "C.UTF-8"}, want: English},
		{name: "unsupported language", env: map[string]string{"LANG": "fr_FR.UTF-8"}, want: English},
		{name: "longer code starting with pt", env: map[string]string{"LANG": "ptx_X"}, want: English},
		{name: "no variables", want: English},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			getenv := func(key string) string { return tt.env[key] }
			if got := FromEnv(getenv); got != tt.want {
				t.Errorf("FromEnv() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestOther(t *testing.T) {
	tests := []struct {
		name string
		lang Language
		want Language
	}{
		{name: "english", lang: English, want: BrazilianPortuguese},
		{name: "brazilian portuguese", lang: BrazilianPortuguese, want: English},
		{name: "zero value counts as english", want: BrazilianPortuguese},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.lang.Other(); got != tt.want {
				t.Errorf("Language(%q).Other() = %q, want %q", tt.lang, got, tt.want)
			}
		})
	}
}
