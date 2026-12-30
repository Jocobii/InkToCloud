package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"

	"github.com/Jocobii/InkToCloud/internal/backup"
	"github.com/Jocobii/InkToCloud/internal/xochitl"
)

// openLibrary opens the notes folder at dir. The caller must close the closer.
func openLibrary(dir string, c console) (*xochitl.Library, io.Closer, error) {
	// A Root cannot be used to reach files outside its folder.
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, nil, fmt.Errorf("open notes folder: %w", err)
	}
	logger := slog.New(slog.NewTextHandler(c.err, nil))
	return xochitl.NewLibrary(root.FS(), logger), root, nil
}

// findByName returns the only document in library with the given name.
func findByName(ctx context.Context, library *xochitl.Library, name string) (backup.Document, error) {
	listing, err := library.List(ctx)
	if err != nil {
		return backup.Document{}, err
	}

	var matches []backup.Document
	for _, doc := range listing.Documents {
		if doc.Name == name {
			matches = append(matches, doc)
		}
	}
	switch len(matches) {
	case 0:
		return backup.Document{}, fmt.Errorf("no document is called %q; check capital letters and accents", name)
	case 1:
		return matches[0], nil
	default:
		return backup.Document{}, fmt.Errorf("%d documents are called %q; rename one and try again", len(matches), name)
	}
}
