// Package xochitl reads documents stored by the reMarkable notes app, which is
// called xochitl.
//
// The app keeps every document in one flat folder. Each item has an ID and a
// metadata file with its visible name and the ID of the folder it belongs to.
package xochitl

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"maps"
	"slices"
	"strings"

	"github.com/Jocobii/InkToCloud/internal/backup"
)

// DefaultDir is where the notes app stores documents on the tablet.
const DefaultDir = "/home/root/.local/share/remarkable/xochitl"

// maxMetadataSize is far above the few hundred bytes of a real metadata file.
const maxMetadataSize = 1 << 20

var errNotMetadata = errors.New("not a metadata file")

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
// An item that cannot be read is logged and reported apart, so one damaged file
// does not prevent the rest from being backed up.
func (l *Library) List(ctx context.Context) (backup.Listing, error) {
	entries, err := l.entriesByID()
	if err != nil {
		return backup.Listing{}, fmt.Errorf("read notes folder: %w", err)
	}

	var listing backup.Listing
	skip := func(id string, err error) {
		l.logger.Warn("skipped unreadable item", "id", backup.DocumentID(id).Short(), "reason", reason(err))
		listing.Unreadable = append(listing.Unreadable, backup.DocumentID(id))
	}

	items := make(map[string]item)
	for _, id := range slices.Sorted(maps.Keys(entries)) {
		if err := ctx.Err(); err != nil {
			return backup.Listing{}, err
		}
		if !slices.Contains(entries[id], id+metadataExt) {
			continue
		}
		it, err := l.readItem(id + metadataExt)
		if err != nil {
			skip(id, err)
			continue
		}
		items[id] = it
	}

	for _, id := range slices.Sorted(maps.Keys(items)) {
		if items[id].Type != typeDocument {
			continue
		}
		folders, trashed := resolvePath(items, id)
		if trashed {
			continue
		}
		files, err := l.snapshot(entries[id])
		if err != nil {
			skip(id, err)
			continue
		}
		listing.Documents = append(listing.Documents, backup.Document{
			ID:          backup.DocumentID(id),
			Name:        items[id].Name,
			Path:        folders,
			Fingerprint: fingerprint(id, files),
			ModTime:     lastChange(id, files),
			Size:        totalSize(files),
		})
	}
	return listing, nil
}

// entriesByID groups the top-level files and folders by the item they belong to.
// Their names are "<id>" or "<id>.<extension>".
func (l *Library) entriesByID() (map[string][]string, error) {
	entries, err := fs.ReadDir(l.files, ".")
	if err != nil {
		return nil, err
	}
	groups := make(map[string][]string)
	for _, entry := range entries {
		id, _, _ := strings.Cut(entry.Name(), ".")
		groups[id] = append(groups[id], entry.Name())
	}
	return groups, nil
}

func (l *Library) readItem(name string) (item, error) {
	info, err := fs.Lstat(l.files, name)
	if err != nil {
		return item{}, err
	}
	// Opening a special file could wait forever, and a huge one fill the memory.
	if !info.Mode().IsRegular() || info.Size() > maxMetadataSize {
		return item{}, errNotMetadata
	}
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

// reason describes an error without quoting file content, which is private.
func reason(err error) string {
	switch {
	case errors.Is(err, fs.ErrPermission):
		return "permission denied"
	case errors.Is(err, fs.ErrNotExist):
		return "file disappeared"
	}
	if errors.Is(err, errNotMetadata) {
		return "not a metadata file"
	}
	var syntax *json.SyntaxError
	var mismatch *json.UnmarshalTypeError
	if errors.As(err, &syntax) || errors.As(err, &mismatch) {
		return "invalid JSON"
	}
	return "read error"
}
