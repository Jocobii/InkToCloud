package xochitl

import (
	"archive/zip"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/Jocobii/InkToCloud/internal/backup"
)

// ErrChanged means a document was modified while it was being packaged. The
// archive may mix old and new pages and must be discarded.
var ErrChanged = errors.New("document changed while packaging")

// derivedExts mark files the notes app can create again from the originals.
var derivedExts = []string{".cache", ".local", ".textconversion", ".thumbnails"}

// fileVersion identifies the state of a file without reading its content.
type fileVersion struct {
	size    int64
	modTime time.Time
}

// Package writes doc to w as an .rmdoc archive, which is a ZIP file with the
// document's original files.
//
// The same content always produces the same bytes. Data is streamed, so memory
// use does not grow with the size of the document. If Package returns an error,
// whatever was written to w must be discarded.
func (l *Library) Package(ctx context.Context, doc backup.Document, w io.Writer) error {
	id := string(doc.ID)
	before, err := l.snapshot(id)
	if err != nil {
		return fmt.Errorf("inspect document %s: %w", shortID(id), err)
	}
	if _, ok := before[id+metadataExt]; !ok {
		return fmt.Errorf("inspect document %s: %w", shortID(id), fs.ErrNotExist)
	}

	archive := zip.NewWriter(w)
	for _, name := range slices.Sorted(maps.Keys(before)) {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := l.addFile(archive, name); err != nil {
			// A page deleted halfway is an edit, not a failure.
			if errors.Is(err, fs.ErrNotExist) {
				err = ErrChanged
			}
			return fmt.Errorf("package document %s: %w", shortID(id), err)
		}
	}
	if err := archive.Close(); err != nil {
		return fmt.Errorf("finish archive of document %s: %w", shortID(id), err)
	}

	after, err := l.snapshot(id)
	if err != nil {
		return fmt.Errorf("inspect document %s again: %w", shortID(id), err)
	}
	if !maps.EqualFunc(before, after, fileVersion.equal) {
		return fmt.Errorf("package document %s: %w", shortID(id), ErrChanged)
	}
	return nil
}

func (v fileVersion) equal(other fileVersion) bool {
	return v.size == other.size && v.modTime.Equal(other.modTime)
}

// addFile copies one file into archive. It stores no modification time, which
// keeps archives of the same content identical.
func (l *Library) addFile(archive *zip.Writer, name string) (err error) {
	src, err := l.files.Open(name)
	if err != nil {
		return err
	}
	defer func() { err = cmp.Or(err, src.Close()) }()

	dst, err := archive.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate})
	if err != nil {
		return err
	}
	_, err = io.Copy(dst, src)
	return err
}

// snapshot records the version of every original file that belongs to id.
//
// Files of unknown types are included, so data added by a future version of the
// notes app is not lost silently.
func (l *Library) snapshot(id string) (map[string]fileVersion, error) {
	entries, err := fs.ReadDir(l.files, ".")
	if err != nil {
		return nil, err
	}

	files := make(map[string]fileVersion)
	for _, entry := range entries {
		if !belongsTo(entry.Name(), id) {
			continue
		}
		if err := l.addVersions(files, entry.Name()); err != nil {
			return nil, err
		}
	}
	return files, nil
}

// addVersions adds the regular files at or below root to files. Links and
// other special files are left out, because they could lead outside the
// document.
func (l *Library) addVersions(files map[string]fileVersion, root string) error {
	return fs.WalkDir(l.files, root, func(name string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.Type().IsRegular() {
			return nil
		}
		var info fs.FileInfo
		if err == nil {
			info, err = entry.Info()
		}
		if errors.Is(err, fs.ErrNotExist) {
			return nil // Deleted since the folder was read.
		}
		if err != nil {
			return err
		}
		files[name] = fileVersion{size: info.Size(), modTime: info.ModTime()}
		return nil
	})
}

// belongsTo reports whether a top-level file or folder holds original data of
// the document id: "<id>" itself or "<id>.<extension>".
func belongsTo(name, id string) bool {
	ext, found := strings.CutPrefix(name, id)
	if !found {
		return false
	}
	return ext == "" || ext[0] == '.' && !slices.Contains(derivedExts, ext)
}
