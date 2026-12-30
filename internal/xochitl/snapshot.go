package xochitl

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"time"
)

// derivedExts mark files the notes app can create again from the originals.
var derivedExts = []string{".cache", ".local", ".textconversion", ".thumbnails"}

// fileVersion identifies the state of a file without reading its content.
type fileVersion struct {
	size    int64
	modTime time.Time
}

func (v fileVersion) equal(other fileVersion) bool {
	return v.size == other.size && v.modTime.Equal(other.modTime)
}

// snapshotOf records the version of every original file that belongs to id.
func (l *Library) snapshotOf(id string) (map[string]fileVersion, error) {
	entries, err := l.entriesByID()
	if err != nil {
		return nil, err
	}
	return l.snapshot(entries[id])
}

// snapshot records the version of every original file at or below names.
//
// Files of unknown types are included, so data added by a future version of the
// notes app is not lost silently.
func (l *Library) snapshot(names []string) (map[string]fileVersion, error) {
	files := make(map[string]fileVersion)
	for _, name := range names {
		if slices.Contains(derivedExts, path.Ext(name)) {
			continue
		}
		if err := l.addVersions(files, name); err != nil {
			return nil, err
		}
	}
	return files, nil
}

// addVersions adds the regular files at or below root to files. Links and
// other special files are left out, because they could lead outside the
// document.
func (l *Library) addVersions(files map[string]fileVersion, root string) error {
	// WalkDir would follow root itself if it is a link.
	if info, err := fs.Lstat(l.files, root); err == nil && info.Mode()&fs.ModeSymlink != 0 {
		return nil
	}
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

// fingerprint summarizes the names, sizes and dates of a document's content.
//
// The metadata file is left out because it also changes when a document is only
// opened. Its useful parts, the name and folder, are compared separately.
func fingerprint(id string, files map[string]fileVersion) string {
	digest := sha256.New()
	for _, name := range slices.Sorted(maps.Keys(files)) {
		if name == id+metadataExt {
			continue
		}
		v := files[name]
		fmt.Fprintf(digest, "%q %d %d\n", name, v.size, v.modTime.UnixNano())
	}
	return hex.EncodeToString(digest.Sum(nil))
}

// lastChange returns the newest date among a document's content files.
func lastChange(id string, files map[string]fileVersion) time.Time {
	var newest time.Time
	for name, v := range files {
		if name != id+metadataExt && v.modTime.After(newest) {
			newest = v.modTime
		}
	}
	return newest
}

func totalSize(files map[string]fileVersion) int64 {
	var total int64
	for _, v := range files {
		total += v.size
	}
	return total
}
