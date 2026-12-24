package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/JVitoroliv3ira/knob/internal/i18n"
)

func TestStoreKeepsLatest(t *testing.T) {
	type save struct {
		seq  int
		lang i18n.Language
	}
	const en, pt = i18n.English, i18n.BrazilianPortuguese
	tests := []struct {
		name  string
		saves []save
		want  string
	}{
		{name: "in order", saves: []save{{1, pt}, {2, en}, {3, pt}}, want: `{"language":"pt-BR"}`},
		{name: "older one in the middle", saves: []save{{2, en}, {1, pt}, {3, pt}}, want: `{"language":"pt-BR"}`},
		{name: "older ones at the end", saves: []save{{3, pt}, {2, en}, {1, en}}, want: `{"language":"pt-BR"}`},
		{name: "same number saves again", saves: []save{{3, en}, {3, pt}}, want: `{"language":"pt-BR"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.json")
			store := NewStore(path)
			for _, s := range tt.saves {
				if err := store.Save(s.seq, Settings{Language: s.lang}); err != nil {
					t.Fatalf("Save(%d) error = %v", s.seq, err)
				}
			}
			checkJSON(t, path, tt.want)
		})
	}
}

// TestStoreIgnoresOlderAfterFailure checks that an older choice does not take
// the place of the last one when the last one could not be saved.
func TestStoreIgnoresOlderAfterFailure(t *testing.T) {
	dir := t.TempDir()
	parent := filepath.Join(dir, "knob")
	writeFile(t, parent, "in the way")
	store := NewStore(filepath.Join(parent, "config.json"))

	if err := store.Save(2, Settings{Language: i18n.BrazilianPortuguese}); err == nil {
		t.Fatal("Save(2) error = nil, want one")
	}
	if err := os.Remove(parent); err != nil {
		t.Fatalf("remove file: %v", err)
	}
	if err := store.Save(1, Settings{Language: i18n.English}); err != nil {
		t.Fatalf("Save(1) error = %v", err)
	}
	checkEntries(t, dir)
}
