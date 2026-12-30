package backup

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
)

// Source packages documents from the tablet.
type Source interface {
	// Package writes doc to w. After an error, what was written is not valid.
	Package(ctx context.Context, doc Document, w io.Writer) error
}

// Destination stores packaged documents.
type Destination interface {
	// Put creates or replaces the backup of doc. It returns nil only when the
	// destination confirmed that it saved the whole archive.
	Put(ctx context.Context, doc Document, archive Archive) error
}

// Archive is a packaged document that is ready to be stored.
type Archive struct {
	Content io.Reader
	Size    int64
	SHA256  string // Lowercase hexadecimal.
}

// Runner backs up documents from a Source to a Destination.
type Runner struct {
	source      Source
	destination Destination
	tempDir     string
}

// NewRunner returns a Runner that keeps unfinished archives in tempDir.
func NewRunner(source Source, destination Destination, tempDir string) *Runner {
	return &Runner{source: source, destination: destination, tempDir: tempDir}
}

// BackUp packages doc and stores it. It returns the size of the archive.
//
// The archive goes to a temporary file first. An incomplete or outdated copy is
// therefore never sent, and large documents do not fill the memory.
func (r *Runner) BackUp(ctx context.Context, doc Document) (size int64, err error) {
	file, err := os.CreateTemp(r.tempDir, "archive-*")
	if err != nil {
		return 0, fmt.Errorf("create temporary file: %w", err)
	}
	defer func() {
		err = errors.Join(err, file.Close(), os.Remove(file.Name()))
	}()

	digest := sha256.New()
	if err := r.source.Package(ctx, doc, io.MultiWriter(file, digest)); err != nil {
		return 0, err
	}
	size, err = file.Seek(0, io.SeekCurrent)
	if err != nil {
		return 0, fmt.Errorf("measure archive: %w", err)
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return 0, fmt.Errorf("rewind archive: %w", err)
	}

	err = r.destination.Put(ctx, doc, Archive{
		// Hides Close, which belongs to this function.
		Content: io.NewSectionReader(file, 0, size),
		Size:    size,
		SHA256:  hex.EncodeToString(digest.Sum(nil)),
	})
	if err != nil {
		return 0, fmt.Errorf("store document: %w", err)
	}
	return size, nil
}
