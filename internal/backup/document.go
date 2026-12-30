// Package backup holds the backup rules and the types they share.
//
// It knows nothing about the tablet's file format or about any cloud service.
package backup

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
}
