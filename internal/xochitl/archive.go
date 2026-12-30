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

	"github.com/Jocobii/InkToCloud/internal/backup"
)

// Package writes doc to w as an .rmdoc archive, which is a ZIP file with the
// document's original files.
//
// The same content always produces the same bytes. Data is streamed, so memory
// use does not grow with the size of the document. If Package returns an error,
// whatever was written to w must be discarded.
func (l *Library) Package(ctx context.Context, doc backup.Document, w io.Writer) error {
	id := string(doc.ID)
	before, err := l.snapshotOf(id)
	if err != nil {
		return fmt.Errorf("inspect document %s: %w", doc.ID.Short(), err)
	}
	if _, ok := before[id+metadataExt]; !ok {
		return fmt.Errorf("inspect document %s: %w", doc.ID.Short(), fs.ErrNotExist)
	}

	archive := zip.NewWriter(w)
	for _, name := range slices.Sorted(maps.Keys(before)) {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := l.addFile(archive, name); err != nil {
			// A page deleted halfway is an edit, not a failure.
			if errors.Is(err, fs.ErrNotExist) {
				err = backup.ErrChanged
			}
			return fmt.Errorf("package document %s: %w", doc.ID.Short(), err)
		}
	}
	if err := archive.Close(); err != nil {
		return fmt.Errorf("finish archive of document %s: %w", doc.ID.Short(), err)
	}

	after, err := l.snapshotOf(id)
	if err != nil {
		return fmt.Errorf("inspect document %s again: %w", doc.ID.Short(), err)
	}
	if !maps.EqualFunc(before, after, fileVersion.equal) {
		return fmt.Errorf("package document %s: %w", doc.ID.Short(), backup.ErrChanged)
	}
	return nil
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
