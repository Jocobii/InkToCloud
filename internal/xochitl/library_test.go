package xochitl

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Jocobii/InkToCloud/internal/backup"
)

func folder(name, parent string) *fstest.MapFile {
	return metadata(name, typeFolder, parent)
}

func document(name, parent string) *fstest.MapFile {
	return metadata(name, typeDocument, parent)
}

func metadata(name, kind, parent string) *fstest.MapFile {
	return &fstest.MapFile{Data: []byte(
		`{"visibleName":"` + name + `","type":"` + kind + `","parent":"` + parent + `"}`)}
}

func TestLibraryList(t *testing.T) {
	tests := []struct {
		name  string
		files fstest.MapFS
		want  []backup.Document
	}{
		{
			name:  "empty folder",
			files: fstest.MapFS{},
		},
		{
			name:  "document at the top level",
			files: fstest.MapFS{"a.metadata": document("Journal", "")},
			want:  []backup.Document{{ID: "a", Name: "Journal"}},
		},
		{
			name: "nested folders, outermost first",
			files: fstest.MapFS{
				"f1.metadata": folder("Psicología", ""),
				"f2.metadata": folder("Semester 1", "f1"),
				"a.metadata":  document("Emotions", "f2"),
			},
			want: []backup.Document{
				{ID: "a", Name: "Emotions", Path: []string{"Psicología", "Semester 1"}},
			},
		},
		{
			name: "documents with the same name are both kept",
			files: fstest.MapFS{
				"b.metadata": document("Notes", ""),
				"a.metadata": document("Notes", ""),
			},
			want: []backup.Document{{ID: "a", Name: "Notes"}, {ID: "b", Name: "Notes"}},
		},
		{
			name: "trashed documents and folders are left out",
			files: fstest.MapFS{
				"a.metadata": document("Trashed", trashID),
				"f.metadata": folder("Trashed folder", trashID),
				"b.metadata": document("Inside trashed folder", "f"),
				"c.metadata": {Data: []byte(`{"visibleName":"Deleted","type":"DocumentType","deleted":true}`)},
			},
		},
		{
			name:  "missing parent folder",
			files: fstest.MapFS{"a.metadata": document("Orphan", "gone")},
			want:  []backup.Document{{ID: "a", Name: "Orphan"}},
		},
		{
			name: "folders that contain each other",
			files: fstest.MapFS{
				"f1.metadata": folder("One", "f2"),
				"f2.metadata": folder("Two", "f1"),
				"a.metadata":  document("Looped", "f1"),
			},
			want: []backup.Document{{ID: "a", Name: "Looped", Path: []string{"Two", "One"}}},
		},
		{
			name: "other files are ignored",
			files: fstest.MapFS{
				"a.metadata": document("Journal", ""),
				"a.content":  {Data: []byte(`{}`)},
				"a/page.rm":  {Data: []byte("ink")},
			},
			want: []backup.Document{{ID: "a", Name: "Journal"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewLibrary(tt.files, slog.New(slog.DiscardHandler)).List(t.Context())
			if err != nil {
				t.Fatalf("List() error = %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("List() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestLibraryListSkipsDamagedMetadata(t *testing.T) {
	const id = "3f2a9c1e-5b7d-4e8a-9c21-7d4e5f6a8b90"
	files := fstest.MapFS{
		id + ".metadata": {Data: []byte(`{"visibleName":"Private title`)},
		"b.metadata":     document("Healthy", ""),
	}
	var log bytes.Buffer

	got, err := NewLibrary(files, slog.New(slog.NewTextHandler(&log, nil))).List(t.Context())
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	want := []backup.Document{{ID: "b", Name: "Healthy"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("List() = %+v, want %+v", got, want)
	}
	if !strings.Contains(log.String(), "3f2a9c1e") {
		t.Errorf("log does not identify the skipped item: %s", log.String())
	}
	if strings.Contains(log.String(), "Private title") {
		t.Errorf("log reveals private content: %s", log.String())
	}
}

func TestLibraryListReportsUnreadableFolder(t *testing.T) {
	missing, err := fs.Sub(fstest.MapFS{}, "missing")
	if err != nil {
		t.Fatal(err)
	}

	_, err = NewLibrary(missing, slog.New(slog.DiscardHandler)).List(t.Context())
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("List() error = %v, want %v", err, fs.ErrNotExist)
	}
}

func TestLibraryListStopsWhenCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	files := fstest.MapFS{"a.metadata": document("Journal", "")}

	_, err := NewLibrary(files, slog.New(slog.DiscardHandler)).List(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("List() error = %v, want %v", err, context.Canceled)
	}
}
