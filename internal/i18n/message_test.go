package i18n

import (
	"encoding/json"
	"maps"
	"os"
	"regexp"
	"slices"
	"testing"
)

func TestMessage(t *testing.T) {
	size := map[string]any{"Width": 60, "Height": 15}
	tests := []struct {
		name string
		lang Language
		id   string
		data map[string]any
		want string
	}{
		{name: "english", lang: English, id: "loading", want: "Loading devices…"},
		{name: "brazilian portuguese", lang: BrazilianPortuguese, id: "loading", want: "Carregando dispositivos…"},
		{name: "zero value is english", id: "loading", want: "Loading devices…"},
		{name: "data in english", lang: English, id: "notice.resize", data: size, want: "Resize to at least 60×15"},
		{name: "data in portuguese", lang: BrazilianPortuguese, id: "notice.resize", data: size, want: "Aumente para pelo menos 60×15"},
		{name: "missing id in english", lang: English, id: "no.such.id", want: "no.such.id"},
		{name: "missing id in portuguese", lang: BrazilianPortuguese, id: "no.such.id", want: "no.such.id"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Message(tt.lang, tt.id, tt.data); got != tt.want {
				t.Errorf("Message(%q, %q) = %q, want %q", tt.lang, tt.id, got, tt.want)
			}
		})
	}
}

// placeholder matches a field of a template, such as {{.Width}}.
var placeholder = regexp.MustCompile(`{{[^}]*}}`)

// TestCatalogsMatch checks that a text added to or changed in one language is
// not forgotten in the other.
func TestCatalogsMatch(t *testing.T) {
	english := readCatalog(t, "locales/en.json")
	portuguese := readCatalog(t, "locales/pt-BR.json")

	ids := maps.Clone(english)
	maps.Copy(ids, portuguese)
	if len(ids) == 0 {
		t.Fatal("the catalogs have no texts")
	}
	for _, id := range slices.Sorted(maps.Keys(ids)) {
		t.Run(id, func(t *testing.T) {
			if english[id] == "" {
				t.Error("the English text is missing or empty")
			}
			if portuguese[id] == "" {
				t.Error("the Portuguese text is missing or empty")
			}
			en, pt := placeholders(english[id]), placeholders(portuguese[id])
			if !slices.Equal(en, pt) {
				t.Errorf("placeholders = %q in English and %q in Portuguese, want the same", en, pt)
			}
		})
	}
}

func readCatalog(t *testing.T, path string) map[string]string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read catalog: %v", err)
	}
	var texts map[string]string
	if err := json.Unmarshal(raw, &texts); err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	return texts
}

// placeholders returns the fields of text in a fixed order, because each
// language may place them differently.
func placeholders(text string) []string {
	return slices.Sorted(slices.Values(placeholder.FindAllString(text, -1)))
}
