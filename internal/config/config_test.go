package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/JVitoroliv3ira/knob/internal/i18n"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    i18n.Language
		wantErr string // start of the error, or empty for none
	}{
		{name: "portuguese", content: `{"language":"pt-BR"}`, want: i18n.BrazilianPortuguese},
		{name: "english", content: `{"language":"en"}`, want: i18n.English},
		{name: "unknown field is ignored", content: `{"language":"pt-BR","theme":"dark"}`, want: i18n.BrazilianPortuguese},
		{name: "no fields", content: `{}`},
		{name: "no language", content: `{"theme":"dark"}`},
		{name: "lowercase region", content: `{"language":"pt-br"}`, wantErr: `unknown language "pt-br"`},
		{name: "unsupported language", content: `{"language":"fr"}`, wantErr: `unknown language "fr"`},
		{name: "empty language", content: `{"language":""}`, wantErr: `unknown language ""`},
		{name: "null language", content: `{"language":null}`, wantErr: `unknown language ""`},
		{name: "language is a number", content: `{"language":1}`, wantErr: "language is not a text"},
		{name: "null", content: `null`, wantErr: "not a JSON object"},
		{name: "array", content: `[]`, wantErr: "not a JSON object"},
		{name: "byte order mark", content: "\ufeff" + `{"language":"en"}`, wantErr: "not a JSON object"},
		{name: "truncated", content: `{"language":"en"`, wantErr: "not a JSON object"},
		{name: "content after the object", content: `{"language":"en"} x`, wantErr: "not a JSON object"},
		{name: "empty file", content: "", wantErr: "not a JSON object"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.json")
			writeFile(t, path, tt.content)

			got, err := Load(path)

			if got.Language != tt.want {
				t.Errorf("Load() language = %q, want %q", got.Language, tt.want)
			}
			checkError(t, err, tt.wantErr, path)
		})
	}
}

func TestLoadWithoutFile(t *testing.T) {
	tests := []struct {
		name    string
		path    func(dir string) string
		wantErr string
	}{
		{name: "missing file", path: func(dir string) string { return filepath.Join(dir, "config.json") }},
		{name: "missing directory", path: func(dir string) string { return filepath.Join(dir, "knob", "config.json") }},
		{name: "path is a directory", path: func(dir string) string { return dir }, wantErr: "is a directory"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := tt.path(t.TempDir())
			got, err := Load(path)
			if got != (Settings{}) {
				t.Errorf("Load() = %+v, want no settings", got)
			}
			checkError(t, err, tt.wantErr, path)
		})
	}
}

func TestSave(t *testing.T) {
	tests := []struct {
		name string
		// before prepares the directory of the configuration at path.
		before func(t *testing.T, path string)
		want   string
	}{
		{name: "missing directory", before: func(*testing.T, string) {}, want: `{"language":"pt-BR"}`},
		{name: "other fields are kept", before: content(`{"language":"en","theme":{"name":"dark","level":1.50}}`),
			want: `{"language":"pt-BR","theme":{"name":"dark","level":1.50}}`},
		{name: "language is added", before: content(`{"theme":"dark"}`), want: `{"language":"pt-BR","theme":"dark"}`},
		{name: "invalid language is replaced", before: content(`{"language":"fr"}`), want: `{"language":"pt-BR"}`},
		{name: "truncated file is replaced", before: content(`{"language":`), want: `{"language":"pt-BR"}`},
		{name: "null is replaced", before: content(`null`), want: `{"language":"pt-BR"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "knob", "config.json")
			tt.before(t, path)

			if err := Save(path, Settings{Language: i18n.BrazilianPortuguese}); err != nil {
				t.Fatalf("Save() error = %v", err)
			}

			checkJSON(t, path, tt.want)
			checkEntries(t, filepath.Dir(path), "config.json")
		})
	}
}

func TestSaveFollowsLink(t *testing.T) {
	t.Run("link to a file", func(t *testing.T) {
		target := filepath.Join(t.TempDir(), "dotfiles.json")
		writeFile(t, target, `{"language":"en","theme":"dark"}`)
		path := linkTo(t, target)

		if err := Save(path, Settings{Language: i18n.BrazilianPortuguese}); err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		if !isLink(t, path) {
			t.Error("config.json is no longer a link")
		}
		checkJSON(t, target, `{"language":"pt-BR","theme":"dark"}`)
		checkEntries(t, filepath.Dir(target), "dotfiles.json")
		checkEntries(t, filepath.Dir(path), "config.json")
	})
	t.Run("broken link becomes a file", func(t *testing.T) {
		path := linkTo(t, filepath.Join(t.TempDir(), "missing.json"))

		if err := Save(path, Settings{Language: i18n.BrazilianPortuguese}); err != nil {
			t.Fatalf("Save() error = %v", err)
		}

		if isLink(t, path) {
			t.Error("config.json is still a link")
		}
		checkJSON(t, path, `{"language":"pt-BR"}`)
		checkEntries(t, filepath.Dir(path), "config.json")
	})
}

// linkTo returns the path of a configuration that is a link to target.
func linkTo(t *testing.T, target string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.Symlink(target, path); err != nil {
		t.Fatalf("create link: %v", err)
	}
	return path
}

func isLink(t *testing.T, path string) bool {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatalf("stat file: %v", err)
	}
	return info.Mode()&os.ModeSymlink != 0
}

// TestReplaceFileCleansUp checks that a rename that fails leaves no temporary
// file. Save refuses a directory before it gets here.
func TestReplaceFileCleansUp(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatalf("create directory: %v", err)
	}
	if err := replaceFile(path, []byte("{}")); err == nil {
		t.Fatal("replaceFile() error = nil, want one")
	}
	checkEntries(t, dir, "config.json")
}

func TestSaveFailure(t *testing.T) {
	t.Run("parent is a file", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "knob"), "keep")
		path := filepath.Join(dir, "knob", "config.json")

		checkError(t, Save(path, Settings{Language: i18n.English}), "not a directory", path)
		checkEntries(t, dir, "knob")
	})
	t.Run("path is a directory", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "config.json")
		if err := os.Mkdir(path, 0o700); err != nil {
			t.Fatalf("create directory: %v", err)
		}
		writeFile(t, filepath.Join(path, "keep"), "keep")

		checkError(t, Save(path, Settings{Language: i18n.English}), "is a directory", path)
		checkEntries(t, dir, "config.json")
		checkEntries(t, path, "keep")
	})
}

// content returns a preparation that writes text to the configuration.
func content(text string) func(*testing.T, string) {
	return func(t *testing.T, path string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatalf("create directory: %v", err)
		}
		writeFile(t, path, text)
	}
}

func writeFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatalf("write file: %v", err)
	}
}

// checkError wants an error that starts with reason and ends with path. An
// empty reason wants no error.
func checkError(t *testing.T, err error, reason, path string) {
	t.Helper()
	if reason == "" {
		if err != nil {
			t.Errorf("error = %v, want none", err)
		}
		return
	}
	if err == nil {
		t.Fatalf("error = nil, want one about %q", reason)
	}
	if !strings.HasPrefix(err.Error(), reason) || !strings.HasSuffix(err.Error(), ": "+path) {
		t.Errorf("error = %q, want it to start with %q and end with the path", err, reason)
	}
}

// checkJSON compares the file with want by value. Numbers are compared as
// written, so a change of precision fails.
func checkJSON(t *testing.T, path, want string) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read file: %v", err)
	}
	if got, want := decode(t, string(raw)), decode(t, want); !reflect.DeepEqual(got, want) {
		t.Errorf("file = %v, want %v", got, want)
	}
}

func decode(t *testing.T, text string) map[string]any {
	t.Helper()
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	var fields map[string]any
	if err := decoder.Decode(&fields); err != nil {
		t.Fatalf("decode %q: %v", text, err)
	}
	return fields
}

// checkEntries wants exactly the names in dir, so a temporary file left behind
// fails.
func checkEntries(t *testing.T, dir string, names ...string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read directory: %v", err)
	}
	var got []string
	for _, entry := range entries {
		got = append(got, entry.Name())
	}
	if !reflect.DeepEqual(got, names) {
		t.Errorf("entries of %s = %q, want %q", dir, got, names)
	}
}
