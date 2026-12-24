// Package config reads and saves the choices the user made in the interface.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/JVitoroliv3ira/knob/internal/i18n"
)

const languageField = "language"

var (
	errNotObject = errors.New("not a JSON object")
	errNotText   = errors.New("language is not a text")
)

// Settings are the saved choices. An empty Language means none was saved.
type Settings struct {
	Language i18n.Language
}

// Load reads the settings of the file at path. A missing file, or one without
// a language, gives no choice and no error. Fields it does not know are
// ignored, so a file of a newer version still works.
func Load(path string) (Settings, error) {
	fields, err := readFields(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Settings{}, nil
	}
	if err != nil {
		return Settings{}, failure(err, path)
	}
	raw, ok := fields[languageField]
	if !ok {
		return Settings{}, nil
	}
	var name string
	if err := json.Unmarshal(raw, &name); err != nil {
		return Settings{}, failure(errNotText, path)
	}
	lang, err := i18n.Parse(name)
	if err != nil {
		return Settings{}, failure(err, path)
	}
	return Settings{Language: lang}, nil
}

// Save writes the settings to the file at path, creating its directory. The
// other fields of the file are kept, and a symbolic link stays a link. Content
// that is not a JSON object is replaced, but a file that cannot be read is
// left alone, because nobody has seen what it holds.
func Save(path string, s Settings) error {
	target, err := resolve(path)
	if err != nil {
		return failure(err, path)
	}
	fields, err := readFields(target)
	if err != nil && !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, errNotObject) {
		return failure(err, path)
	}
	if fields == nil {
		fields = map[string]json.RawMessage{}
	}
	if fields[languageField], err = json.Marshal(s.Language); err != nil {
		return failure(err, path)
	}
	content, err := json.MarshalIndent(fields, "", "  ")
	if err != nil {
		return failure(err, path)
	}
	if err := replaceFile(target, append(content, '\n')); err != nil {
		return failure(err, path)
	}
	return nil
}

// readFields returns the fields of the JSON object in the file at path, not
// decoded, so the unknown ones can be written back as they were.
func readFields(path string) (map[string]json.RawMessage, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(content, &fields); err != nil {
		return nil, fmt.Errorf("%w (%w)", errNotObject, err)
	}
	if fields == nil {
		// The text "null" decodes without an error.
		return nil, errNotObject
	}
	return fields, nil
}

// resolve follows the symbolic links of path. A path that does not lead to a
// file yet is returned as it is.
func resolve(path string) (string, error) {
	target, err := filepath.EvalSymlinks(path)
	if errors.Is(err, fs.ErrNotExist) {
		return path, nil
	}
	return target, err
}

// replaceFile puts content in the file at path in one rename, so a reader
// never sees half of it. The temporary file is in the same directory, because
// a rename does not cross file systems.
func replaceFile(path string, content []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	temp, err := os.CreateTemp(dir, ".config-*.json")
	if err != nil {
		return err
	}
	_, err = temp.Write(content)
	if closeErr := temp.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(temp.Name(), path)
	}
	if err != nil {
		return errors.Join(err, os.Remove(temp.Name()))
	}
	return nil
}

// failure starts with the reason and ends with the path. The interface cuts a
// long message on the right, and the reason is what must stay. The errors of
// the os package put the path first, so only their cause is used.
func failure(err error, path string) error {
	var pathErr *fs.PathError
	var linkErr *os.LinkError
	switch {
	case errors.As(err, &pathErr):
		err = pathErr.Err
	case errors.As(err, &linkErr):
		err = linkErr.Err
	}
	return fmt.Errorf("%w: %s", err, path)
}
