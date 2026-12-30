// Package backup holds the backup rules and the types they share.
//
// It knows nothing about the tablet's file format or about any cloud service.
package backup

import "time"

// DocumentID identifies a document for its whole life, even if it is renamed
// or moved.
type DocumentID string

// Document describes a notebook, PDF or ebook as its owner sees it.
type Document struct {
	ID   DocumentID
	Name string

	// Path lists the folders that contain the document, outermost first.
	// It is empty for a document at the top level.
	Path []string

	// Fingerprint changes whenever the content may have changed. Comparing it is
	// much cheaper than packaging the document.
	Fingerprint string

	// ModTime is when the content last changed.
	ModTime time.Time

	// Size is the total size of the original files, in bytes.
	Size int64
}

// Listing is the content of a Source at one moment.
type Listing struct {
	Documents []Document

	// Unreadable items exist but could not be read. They must not be mistaken
	// for deleted documents.
	Unreadable []DocumentID
}

// Short returns enough of an ID to find a document without filling the log.
func (id DocumentID) Short() string {
	const length = 8
	return string(id[:min(length, len(id))])
}
