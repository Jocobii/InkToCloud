package xochitl

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// These tests use a real folder, because special files behave differently there.
func TestLibraryIgnoresSpecialFiles(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	good := `{"visibleName":"Diary","type":"DocumentType","parent":""}`
	write("a.metadata", good)
	write("b.metadata", good)
	write("b/private.rm", "from another document")
	write("huge.metadata", good+strings.Repeat(" ", maxMetadataSize))
	if err := os.Symlink("b", filepath.Join(dir, "a")); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(filepath.Join(dir, "pipe.metadata"), 0o600); err != nil {
		t.Fatal(err)
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	library := newLibrary(root.FS())

	got, err := library.List(t.Context())
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(got.Documents) != 2 || len(got.Unreadable) != 2 {
		t.Fatalf("List() = %d documents and %d unreadable, want 2 and 2", len(got.Documents), len(got.Unreadable))
	}
	var archive bytes.Buffer
	if err := library.Package(t.Context(), got.Documents[0], &archive); err != nil {
		t.Fatalf("Package() error = %v", err)
	}
	if strings.Contains(archive.String(), "private.rm") {
		t.Error("the archive of one document contains files of another")
	}
}
