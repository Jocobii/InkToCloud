// Package xochitl reads documents stored by the reMarkable notes app, which is
// called xochitl.
//
// The app keeps every document in one flat folder. Each item has an ID and a
// metadata file with its visible name and the ID of the folder it belongs to.
package xochitl

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"path"
	"slices"
	"strings"

	"github.com/Jocobii/InkToCloud/internal/backup"
)

// DefaultDir is where the notes app stores documents on the tablet.
const DefaultDir = "/home/root/.local/share/remarkable/xochitl"

const (
	metadataExt = ".metadata"
	trashID     = "trash"

	typeDocument = "DocumentType"
	typeFolder   = "CollectionType"
)

// Library gives access to the documents in a notes folder.
//
// It reads through fs.FS, which has no way to write, so a Library cannot change
// the owner's notes.
type Library struct {
	files  fs.FS
	logger *slog.Logger
}

// NewLibrary returns a Library that reads from files and reports skipped items
// to logger.
func NewLibrary(files fs.FS, logger *slog.Logger) *Library {
	return &Library{files: files, logger: logger}
}

// item is the part of a metadata file that InkToCloud needs.
type item struct {
	Name    string `json:"visibleName"`
	Type    string `json:"type"`
	Parent  string `json:"parent"`
	Deleted bool   `json:"deleted"`
}

// List returns the documents that are not in the trash, sorted by ID.
//
// An item with unreadable metadata is logged and skipped, so one damaged file
// does not prevent the rest from being backed up.
func (l *Library) List(ctx context.Context) ([]backup.Document, error) {
	items, err := l.readItems(ctx)
	if err != nil {
		return nil, err
	}

	var docs []backup.Document
	for id, it := range items {
		if it.Type != typeDocument {
			continue
		}
		folders, trashed := resolvePath(items, id)
		if trashed {
			continue
		}
		docs = append(docs, backup.Document{
			ID:   backup.DocumentID(id),
			Name: it.Name,
			Path: folders,
		})
	}

	slices.SortFunc(docs, func(a, b backup.Document) int {
		return cmp.Compare(a.ID, b.ID)
	})
	return docs, nil
}

func (l *Library) readItems(ctx context.Context) (map[string]item, error) {
	entries, err := fs.ReadDir(l.files, ".")
	if err != nil {
		return nil, fmt.Errorf("read notes folder: %w", err)
	}

	items := make(map[string]item)
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if entry.IsDir() || path.Ext(entry.Name()) != metadataExt {
			continue
		}

		id := strings.TrimSuffix(entry.Name(), metadataExt)
		it, err := l.readItem(entry.Name())
		if err != nil {
			l.logger.Warn("skipped item with unreadable metadata",
				"id", shortID(id), "reason", reason(err))
			continue
		}
		items[id] = it
	}
	return items, nil
}

func (l *Library) readItem(name string) (item, error) {
	data, err := fs.ReadFile(l.files, name)
	if err != nil {
		return item{}, err
	}
	var it item
	if err := json.Unmarshal(data, &it); err != nil {
		return item{}, err
	}
	return it, nil
}

// resolvePath follows parent IDs to build the folder path of an item. It also
// reports whether the item, or any folder above it, was deleted.
//
// If a parent is missing or the chain loops, the path starts at the last folder
// that could be found. The document is still backed up.
func resolvePath(items map[string]item, id string) (folders []string, trashed bool) {
	seen := make(map[string]bool)
	for current := id; ; {
		it, found := items[current]
		if !found || seen[current] {
			break
		}
		seen[current] = true

		if it.Deleted || it.Parent == trashID {
			return nil, true
		}
		if current != id && it.Type == typeFolder {
			folders = append(folders, it.Name)
		}
		current = it.Parent
	}
	slices.Reverse(folders)
	return folders, false
}

// shortID returns enough of an ID to find a document without filling the log.
func shortID(id string) string {
	const length = 8
	if len(id) <= length {
		return id
	}
	return id[:length]
}

// reason describes an error without quoting file content, which is private.
func reason(err error) string {
	switch {
	case errors.Is(err, fs.ErrPermission):
		return "permission denied"
	case errors.Is(err, fs.ErrNotExist):
		return "file disappeared"
	}
	var syntax *json.SyntaxError
	var mismatch *json.UnmarshalTypeError
	if errors.As(err, &syntax) || errors.As(err, &mismatch) {
		return "invalid JSON"
	}
	return "read error"
}
