package backup

import "errors"

// Sources and destinations wrap these errors so that the rules can react to
// them without knowing any detail.
var (
	// ErrChanged means a document was modified while it was being packaged. The
	// archive may mix old and new pages and must be discarded.
	ErrChanged = errors.New("document changed while packaging")

	// ErrTooLarge means the destination does not accept documents of this size.
	ErrTooLarge = errors.New("document is too large")

	// ErrRefused means the destination will never accept this version of a
	// document, so sending it again is pointless.
	ErrRefused = errors.New("document was refused")

	// ErrUnknownDocument means the destination has no backup of a document.
	ErrUnknownDocument = errors.New("destination does not have this document")

	// ErrUnavailable means the destination cannot take any document right now,
	// so trying the next one is pointless.
	ErrUnavailable = errors.New("destination is unavailable")
)
