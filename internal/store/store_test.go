package store

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Jocobii/InkToCloud/internal/backup"
)

const receiverURL = "https://script.google.com/macros/s/example/exec"

func TestFileSaveAndLoad(t *testing.T) {
	file := NewFile(filepath.Join(t.TempDir(), "state.json"), receiverURL)
	want := backup.State{
		Documents: map[backup.DocumentID]backup.Record{
			"a": {Name: "Journal", Path: []string{"Work"}, Fingerprint: "f", SHA256: "s"},
			"b": {Name: "Old", Retired: true},
		},
		LastRun: backup.LastRun{
			Finished: time.Date(2026, 12, 29, 23, 0, 0, 0, time.UTC),
			Report:   backup.Report{Uploaded: 2},
			Failures: 1,
		},
	}

	if err := file.Save(want); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	got, err := file.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Load() = %+v, want %+v", got, want)
	}
}

func TestFileLoadStartsEmpty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	tests := map[string]string{
		"damaged":       `{"version":1,"documents":{"a"`,
		"other version": `{"version":99,"documents":{"a":{"name":"Journal"}}}`,
		"no receiver":   `{"version":1,"documents":{"a":{"name":"Journal"}}}`,
		"empty":         ``,
	}
	check := func(t *testing.T) {
		t.Helper()
		got, err := NewFile(path, receiverURL).Load()
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		if got.Documents == nil || len(got.Documents) != 0 {
			t.Errorf("Load() documents = %v, want an empty map", got.Documents)
		}
	}

	t.Run("missing", check)
	for name, data := range tests {
		t.Run(name, func(t *testing.T) {
			if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
				t.Fatal(err)
			}
			check(t)
		})
	}
}

func TestFileLoadIgnoresAnotherReceiver(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	saved := backup.State{
		Documents: map[backup.DocumentID]backup.Record{"a": {Name: "Journal"}},
		LastRun:   backup.LastRun{Failures: 5},
	}
	if err := NewFile(path, receiverURL).Save(saved); err != nil {
		t.Fatal(err)
	}

	got, err := NewFile(path, "https://script.google.com/macros/s/other/exec").Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Documents) != 0 || got.LastRun.Failures != 0 {
		t.Errorf("Load() = %+v, want an empty state", got)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "script.google.com") {
		t.Error("the state file reveals the receiver's address")
	}
}
