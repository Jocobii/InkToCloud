package backup

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"os"
	"slices"
	"time"
)

// maxFailuresInARow stops a run when the destination keeps failing.
const maxFailuresInARow = 3

// MaxArchiveSize is the largest archive that is backed up, in bytes. The
// receiver has the same limit.
const MaxArchiveSize = 35 << 20

// TempPrefix starts the name of every unfinished archive.
const TempPrefix = "archive-"

// Source reads documents from the tablet.
type Source interface {
	// List returns every document that is not deleted.
	List(ctx context.Context) (Listing, error)

	// Package writes doc to w. After an error, what was written is not valid.
	Package(ctx context.Context, doc Document, w io.Writer) error
}

// Destination stores packaged documents. Its methods return nil only when the
// destination confirmed the change.
type Destination interface {
	// Put creates or replaces the backup of doc.
	Put(ctx context.Context, doc Document, archive Archive) error

	// Move applies the name and folder of doc to its backup.
	Move(ctx context.Context, doc Document) error

	// Retire sets aside the backup of a document that left the tablet.
	Retire(ctx context.Context, doc Document) error
}

// StateStore remembers what the destination confirmed.
type StateStore interface {
	Load() (State, error)
	Save(state State) error
}

// Archive is a packaged document that is ready to be stored.
type Archive struct {
	Content io.Reader
	Size    int64
	SHA256  string // Lowercase hexadecimal.
}

// Options adjust one run.
type Options struct {
	// Only limits the run to one document. Nothing is retired.
	Only DocumentID

	// QuietTime postpones documents that changed more recently than this, since
	// the owner may still be writing.
	QuietTime time.Duration

	// MaxSize postpones larger documents. Zero means no limit.
	MaxSize int64

	// TimeLimit postpones the documents that are left once a run has taken this
	// long. Zero means no limit.
	TimeLimit time.Duration

	// RespectWaits postpones documents that failed recently.
	RespectWaits bool

	// RetireAll retires missing documents even if many disappeared at once.
	RetireAll bool
}

// Runner backs up the documents of a Source to a Destination.
type Runner struct {
	source      Source
	destination Destination
	store       StateStore
	tempDir     string
	logger      *slog.Logger
	now         func() time.Time
	maxArchive  int64
}

// NewRunner returns a Runner that keeps unfinished archives in tempDir.
func NewRunner(source Source, destination Destination, store StateStore, tempDir string, logger *slog.Logger) *Runner {
	return &Runner{
		source:      source,
		destination: destination,
		store:       store,
		tempDir:     tempDir,
		logger:      logger,
		now:         time.Now,
		maxArchive:  MaxArchiveSize,
	}
}

// Run backs up what changed since the last run. The report is valid even when
// Run returns an error, which means the run could not be completed.
//
// A problem with one document is counted and logged, and does not stop the
// others. Progress is saved after every document, so an interrupted run
// continues where it was.
func (r *Runner) Run(ctx context.Context, options Options) (Report, error) {
	listing, err := r.source.List(ctx)
	if err != nil {
		return Report{}, err
	}
	state, err := r.store.Load()
	if err != nil {
		return Report{}, err
	}

	if state.Troubles == nil {
		state.Troubles = make(map[DocumentID]Trouble)
	}

	run := &run{Runner: r, options: options, state: state, started: r.now()}
	runErr := run.backUpAll(ctx, listing.Documents)
	if runErr == nil && options.Only == "" {
		runErr = run.retireMissing(ctx, listing)
	}

	run.state.LastRun = LastRun{Finished: r.now(), Report: run.report}
	if runErr != nil {
		run.state.LastRun.Failures = state.LastRun.Failures + 1
	}
	return run.report, errors.Join(runErr, r.store.Save(run.state))
}

// run is the progress of a single run.
type run struct {
	*Runner
	options  Options
	state    State
	report   Report
	started  time.Time
	failures int // In a row.
}

func (r *run) backUpAll(ctx context.Context, docs []Document) error {
	// The latest work comes first, in case the run is cut short. Documents that
	// keep failing come last, so that they cannot block the others.
	docs = slices.Clone(docs)
	slices.SortStableFunc(docs, func(a, b Document) int {
		return cmp.Or(
			cmp.Compare(r.state.Troubles[a.ID].Failures, r.state.Troubles[b.ID].Failures),
			b.ModTime.Compare(a.ModTime),
		)
	})
	for _, doc := range docs {
		if r.options.Only != "" && doc.ID != r.options.Only {
			continue
		}
		if r.options.TimeLimit > 0 && r.now().Sub(r.started) >= r.options.TimeLimit {
			r.report.Postponed++
			continue
		}
		if err := r.finish(ctx, doc.ID, r.backUp(ctx, doc)); err != nil {
			return err
		}
	}
	return nil
}

// finish counts the result of one document. It returns an error only if the run
// must stop.
func (r *run) finish(ctx context.Context, id DocumentID, err error) error {
	switch {
	case err == nil:
		r.failures = 0
		return nil
	case ctx.Err() != nil:
		return ctx.Err()
	case errors.Is(err, ErrUnavailable):
		// This document may be the cause, for example if it is too slow to send.
		r.recordTrouble(id)
		return err
	case errors.Is(err, ErrChanged):
		r.report.Postponed++
		return nil
	case errors.Is(err, ErrRefused):
		r.report.Refused++
		r.logger.Warn("document was refused", "id", id.Short())
		return nil
	}

	r.recordTrouble(id)
	r.report.Failed++
	r.failures++
	r.logger.Error("document not backed up", "id", id.Short(), "error", err)
	if r.failures >= maxFailuresInARow {
		return fmt.Errorf("stopped after %d failures in a row", r.failures)
	}
	return nil
}

func (r *run) recordTrouble(id DocumentID) {
	r.state.Troubles[id] = Trouble{Failures: r.state.Troubles[id].Failures + 1, Last: r.now()}
}

// backUp brings the backup of doc up to date.
func (r *run) backUp(ctx context.Context, doc Document) error {
	record, known := r.state.Documents[doc.ID]
	sameContent := known && record.Fingerprint == doc.Fingerprint

	switch {
	case sameContent && record.TooLarge:
		r.report.TooLarge++
		return nil
	case sameContent && record.matches(doc):
		if record.Refused {
			r.report.Refused++
		} else {
			r.report.Unchanged++
		}
		return nil
	case r.options.RespectWaits && r.state.Troubles[doc.ID].waiting(r.now()):
		r.report.Postponed++
		return nil
	case sameContent && !record.Refused:
		return r.move(ctx, doc, record)
	case r.beingEdited(doc),
		r.options.MaxSize > 0 && doc.Size > r.options.MaxSize:
		r.report.Postponed++
		return nil
	}
	return r.upload(ctx, doc, record)
}

// beingEdited reports whether doc changed a moment ago. A date far in the future
// comes from a wrong clock and says nothing.
func (r *run) beingEdited(doc Document) bool {
	return r.now().Sub(doc.ModTime).Abs() < r.options.QuietTime
}

func (r *run) move(ctx context.Context, doc Document, record Record) error {
	err := r.destination.Move(ctx, doc)
	if errors.Is(err, ErrUnknownDocument) {
		// The owner removed the backup. Create it again.
		return r.upload(ctx, doc, Record{})
	}
	if err != nil {
		return fmt.Errorf("move backup: %w", err)
	}
	r.report.Moved++
	return r.remember(doc, record.SHA256)
}

// upload packages doc and stores it, unless the content is the same as before.
//
// The archive goes to a temporary file first. An incomplete or outdated copy is
// therefore never sent, and large documents do not fill the memory. Writing
// stops at the size limit, so they do not fill the storage either.
func (r *run) upload(ctx context.Context, doc Document, record Record) (err error) {
	file, err := os.CreateTemp(r.tempDir, TempPrefix+"*")
	if err != nil {
		return fmt.Errorf("create temporary file: %w", err)
	}
	defer func() {
		err = errors.Join(err, file.Close(), os.Remove(file.Name()))
	}()

	digest := sha256.New()
	limited := &limitedWriter{w: io.MultiWriter(file, digest), left: r.maxArchive}
	err = r.source.Package(ctx, doc, limited)
	if errors.Is(err, ErrTooLarge) {
		return r.skipTooLarge(doc)
	}
	if err != nil {
		return err
	}
	size, err := file.Seek(0, io.SeekCurrent)
	if err != nil {
		return fmt.Errorf("measure archive: %w", err)
	}
	hash := hex.EncodeToString(digest.Sum(nil))
	if hash == record.SHA256 && record.matches(doc) {
		r.report.Unchanged++
		return r.remember(doc, hash)
	}

	err = r.destination.Put(ctx, doc, Archive{
		Content: io.NewSectionReader(file, 0, size),
		Size:    size,
		SHA256:  hash,
	})
	if errors.Is(err, ErrTooLarge) {
		return r.skipTooLarge(doc)
	}
	if errors.Is(err, ErrRefused) {
		refused := newRecord(doc, "")
		refused.Refused = true
		return errors.Join(err, r.save(doc.ID, refused))
	}
	if err != nil {
		return fmt.Errorf("store document: %w", err)
	}
	r.report.Uploaded++
	r.report.Bytes += size
	return r.remember(doc, hash)
}

// skipTooLarge remembers doc, so it is not packaged again until it changes.
func (r *run) skipTooLarge(doc Document) error {
	r.report.TooLarge++
	r.logger.Warn("document is too large to back up", "id", doc.ID.Short())
	record := newRecord(doc, "")
	record.TooLarge = true
	return r.save(doc.ID, record)
}

// limitedWriter fails with ErrTooLarge instead of writing more than left bytes.
type limitedWriter struct {
	w    io.Writer
	left int64
}

func (l *limitedWriter) Write(p []byte) (int, error) {
	if int64(len(p)) > l.left {
		return 0, ErrTooLarge
	}
	n, err := l.w.Write(p)
	l.left -= int64(n)
	return n, err
}

// retireMissing sets aside the backups of documents that left the tablet.
func (r *run) retireMissing(ctx context.Context, listing Listing) error {
	present := make(map[DocumentID]bool)
	for _, doc := range listing.Documents {
		present[doc.ID] = true
	}
	for _, id := range listing.Unreadable {
		present[id] = true
	}
	maps.DeleteFunc(r.state.Troubles, func(id DocumentID, _ Trouble) bool {
		return !present[id]
	})
	var missing []DocumentID
	active := 0
	for id, record := range r.state.Documents {
		if record.Retired {
			continue
		}
		active++
		if !present[id] {
			missing = append(missing, id)
		}
	}
	if !r.options.RetireAll && suspicious(len(missing), active) {
		r.report.Missing = len(missing)
		r.logger.Warn("many documents disappeared at once; their backups stay where they are", "count", len(missing))
		return nil
	}

	slices.SortFunc(missing, cmp.Compare[DocumentID])
	for _, id := range missing {
		if err := r.finish(ctx, id, r.retire(ctx, id)); err != nil {
			return err
		}
	}
	return nil
}

// suspicious reports whether so many documents are gone that a fault is more
// likely than the owner deleting them.
func suspicious(missing, active int) bool {
	return missing > 10 || missing > 2 && missing*5 > active
}

func (r *run) retire(ctx context.Context, id DocumentID) error {
	record := r.state.Documents[id]
	err := r.destination.Retire(ctx, Document{ID: id, Name: record.Name, Path: record.Path})
	if err != nil && !errors.Is(err, ErrUnknownDocument) {
		return fmt.Errorf("retire backup: %w", err)
	}
	r.report.Retired++
	record.Retired = true
	return r.save(id, record)
}

func (r *run) remember(doc Document, hash string) error {
	return r.save(doc.ID, newRecord(doc, hash))
}

func (r *run) save(id DocumentID, record Record) error {
	r.state.Documents[id] = record
	delete(r.state.Troubles, id)
	return r.store.Save(r.state)
}

func newRecord(doc Document, hash string) Record {
	return Record{Name: doc.Name, Path: doc.Path, Fingerprint: doc.Fingerprint, SHA256: hash}
}

// matches reports whether the backup is in the right place with the right name.
func (r Record) matches(doc Document) bool {
	return !r.Retired && r.Name == doc.Name && slices.Equal(r.Path, doc.Path)
}
