// Package store keeps the backup state in a file on the tablet.
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/Jocobii/InkToCloud/internal/atomicfile"
	"github.com/Jocobii/InkToCloud/internal/backup"
)

const formatVersion = 1

// File stores the state as JSON. Only the owner can read it, because it contains
// the names of documents and folders.
type File struct {
	path string
}

// NewFile returns a File that uses path.
func NewFile(path string) *File {
	return &File{path: path}
}

type content struct {
	Version int `json:"version"`
	backup.State
}

// Load returns the saved state, or an empty one if there is none.
//
// Damaged state is treated as empty. The next run then compares everything with
// the destination again, which is slower but loses nothing.
func (f *File) Load() (backup.State, error) {
	data, err := os.ReadFile(f.path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return backup.State{}, fmt.Errorf("read state: %w", err)
	}

	var c content
	if err != nil || json.Unmarshal(data, &c) != nil || c.Version != formatVersion {
		c = content{}
	}
	if c.Documents == nil {
		c.Documents = make(map[backup.DocumentID]backup.Record)
	}
	return c.State, nil
}

// Save replaces the saved state.
func (f *File) Save(state backup.State) error {
	data, err := json.Marshal(content{Version: formatVersion, State: state})
	if err != nil {
		return fmt.Errorf("save state: %w", err)
	}
	if err := atomicfile.Write(f.path, data); err != nil {
		return fmt.Errorf("save state: %w", err)
	}
	return nil
}
