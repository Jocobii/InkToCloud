package xochitl

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"testing/fstest"
	"time"

	"github.com/Jocobii/InkToCloud/internal/backup"
)

var journal = backup.Document{ID: "a", Name: "Journal"}

func notebook() fstest.MapFS {
	return fstest.MapFS{
		"a.metadata": document("Journal", ""),
		"a.content":  {Data: []byte(`{"fileType":"notebook"}`)},
		"a/page1.rm": {Data: []byte("first page")},
		"a/page2.rm": {Data: []byte("second page")},
	}
}

func newLibrary(files fs.FS) *Library {
	return NewLibrary(files, slog.New(slog.DiscardHandler))
}

func unzip(t *testing.T, data []byte) map[string]string {
	t.Helper()
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("open archive: %v", err)
	}
	files := make(map[string]string)
	for _, f := range r.File {
		src, err := f.Open()
		if err != nil {
			t.Fatalf("open %s: %v", f.Name, err)
		}
		content, err := io.ReadAll(src)
		if err != nil {
			t.Fatalf("read %s: %v", f.Name, err)
		}
		files[f.Name] = string(content)
	}
	return files
}

func TestLibraryPackageContainsOriginalFiles(t *testing.T) {
	files := notebook()
	files["a.pdf"] = &fstest.MapFile{Data: []byte("original PDF")}
	files["a.future"] = &fstest.MapFile{Data: []byte("unknown type")}
	// None of these belong in the archive.
	files["a.thumbnails/page1.png"] = &fstest.MapFile{Data: []byte("preview")}
	files["a.local"] = &fstest.MapFile{Data: []byte("{}")}
	files["ab.metadata"] = document("Another document", "")
	files["ab/page1.rm"] = &fstest.MapFile{Data: []byte("private")}
	files["a/link.rm"] = &fstest.MapFile{Data: []byte("elsewhere"), Mode: fs.ModeSymlink}

	var archive bytes.Buffer
	if err := newLibrary(files).Package(t.Context(), journal, &archive); err != nil {
		t.Fatalf("Package() error = %v", err)
	}

	want := map[string]string{
		"a.metadata": string(files["a.metadata"].Data),
		"a.content":  `{"fileType":"notebook"}`,
		"a.pdf":      "original PDF",
		"a.future":   "unknown type",
		"a/page1.rm": "first page",
		"a/page2.rm": "second page",
	}
	if got := unzip(t, archive.Bytes()); !reflect.DeepEqual(got, want) {
		t.Errorf("archive = %v, want %v", got, want)
	}
}

func TestLibraryPackageIsReproducible(t *testing.T) {
	var first, second bytes.Buffer
	files := notebook()
	if err := newLibrary(files).Package(t.Context(), journal, &first); err != nil {
		t.Fatalf("Package() error = %v", err)
	}
	for _, f := range files {
		f.ModTime = f.ModTime.Add(time.Hour)
	}
	if err := newLibrary(files).Package(t.Context(), journal, &second); err != nil {
		t.Fatalf("Package() error = %v", err)
	}

	if !bytes.Equal(first.Bytes(), second.Bytes()) {
		t.Error("the same content produced different archives")
	}
}

// editingWriter changes the notebook the first time something is written, as if
// the owner kept writing during the backup.
type editingWriter struct {
	edit func()
}

func (w *editingWriter) Write(p []byte) (int, error) {
	if w.edit != nil {
		w.edit()
		w.edit = nil
	}
	return len(p), nil
}

func TestLibraryPackageDetectsChanges(t *testing.T) {
	tests := []struct {
		name string
		edit func(fstest.MapFS)
	}{
		{"page edited", func(files fstest.MapFS) {
			files["a/page1.rm"] = &fstest.MapFile{Data: []byte("FIRST PAGE"), ModTime: time.Now()}
		}},
		{"page added", func(files fstest.MapFS) {
			files["a/page3.rm"] = &fstest.MapFile{Data: []byte("third page")}
		}},
		{"page deleted", func(files fstest.MapFS) {
			delete(files, "a/page1.rm")
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files := notebook()
			// Too large for the ZIP writer to buffer, so the edit happens
			// before the pages are read.
			files["a.content"] = &fstest.MapFile{Data: incompressible(256 << 10)}
			w := &editingWriter{edit: func() { tt.edit(files) }}

			err := newLibrary(files).Package(t.Context(), journal, w)
			if !errors.Is(err, backup.ErrChanged) {
				t.Errorf("Package() error = %v, want %v", err, backup.ErrChanged)
			}
		})
	}
}

// incompressible returns n repeatable bytes that ZIP cannot shrink much.
func incompressible(n int) []byte {
	data := make([]byte, n)
	state := uint32(1)
	for i := range data {
		state ^= state << 13
		state ^= state >> 17
		state ^= state << 5
		data[i] = byte(state)
	}
	return data
}

func TestLibraryPackageErrors(t *testing.T) {
	t.Run("unknown document", func(t *testing.T) {
		doc := backup.Document{ID: "missing"}
		err := newLibrary(notebook()).Package(t.Context(), doc, io.Discard)
		if !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("Package() error = %v, want %v", err, fs.ErrNotExist)
		}
	})

	t.Run("canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		err := newLibrary(notebook()).Package(ctx, journal, io.Discard)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Package() error = %v, want %v", err, context.Canceled)
		}
	})
}

// TestLibraryPackageLeavesSourceUntouched uses real files, because the promise
// is about the owner's disk.
func TestLibraryPackageLeavesSourceUntouched(t *testing.T) {
	dir := t.TempDir()
	if err := os.CopyFS(dir, notebook()); err != nil {
		t.Fatal(err)
	}
	before := describe(t, dir)

	if err := newLibrary(os.DirFS(dir)).Package(t.Context(), journal, io.Discard); err != nil {
		t.Fatalf("Package() error = %v", err)
	}

	if after := describe(t, dir); !reflect.DeepEqual(before, after) {
		t.Errorf("source changed: before %v, after %v", before, after)
	}
}

func describe(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := make(map[string]string)
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files[path] = info.ModTime().String() + info.Mode().String() + string(content)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}
