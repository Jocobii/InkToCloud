// Package store keeps the backup state in a file on the tablet.
package store

import (
	"crypto/sha256"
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
	path     string
	receiver string
}

// NewFile returns a File that uses path. What it remembers is only valid for the
// receiver at receiverURL.
func NewFile(path, receiverURL string) *File {
	return &File{path: path, receiver: fingerprint(receiverURL)}
}

// fingerprint identifies a receiver without revealing its address.
func fingerprint(receiverURL string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(receiverURL)))
}

type content struct {
	Version  int    `json:"version"`
	Receiver string `json:"receiver"`
	backup.State
}

// Load returns the saved state, or an empty one if there is none.
//
// Damaged state is treated as empty. The next run then compares everything with
// the destination again, which is slower but loses nothing. The same happens if
// the state belongs to another receiver, which may not have any backup.
func (f *File) Load() (backup.State, error) {
	data, err := os.ReadFile(f.path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return backup.State{}, fmt.Errorf("read state: %w", err)
	}

	var c content
	if err != nil || json.Unmarshal(data, &c) != nil || c.Version != formatVersion || c.Receiver != f.receiver {
		c = content{}
	}
	if c.Documents == nil {
		c.Documents = make(map[backup.DocumentID]backup.Record)
	}
	return c.State, nil
}

// Save replaces the saved state.
func (f *File) Save(state backup.State) error {
	data, err := json.Marshal(content{Version: formatVersion, Receiver: f.receiver, State: state})
	if err != nil {
		return fmt.Errorf("save state: %w", err)
	}
	if err := atomicfile.Write(f.path, data); err != nil {
		return fmt.Errorf("save state: %w", err)
	}
	return nil
}
