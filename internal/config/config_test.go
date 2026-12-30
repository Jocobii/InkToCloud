package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var example = Config{ReceiverURL: "https://example.com/exec", Key: "secret"}

func TestSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new", "config.json")
	if err := Save(path, Config{ReceiverURL: "old", Key: "old"}); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if err := Save(path, example); err != nil {
		t.Fatalf("Save() again, error = %v", err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got != example {
		t.Errorf("Load() = %+v, want %+v", got, example)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Errorf("permissions = %o, want 600", got)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Errorf("folder has %d files, want 1", len(entries))
	}
}

func TestLoadErrors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if _, err := Load(path); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("missing file: error = %v, want %v", err, fs.ErrNotExist)
	}

	if err := os.WriteFile(path, []byte(`{"key":"secret`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil || strings.Contains(err.Error(), "secret") {
		t.Errorf("damaged file: error = %v, want one that does not quote the key", err)
	}

	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); !errors.Is(err, ErrExposed) {
		t.Errorf("exposed file: error = %v, want %v", err, ErrExposed)
	}
}
