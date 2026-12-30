package backup

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

var (
	now       = time.Date(2026, 12, 29, 23, 0, 0, 0, time.UTC)
	errFailed = errors.New("failed")
)

// fakeTablet is a Source whose documents contain their own fingerprint.
type fakeTablet struct {
	listing Listing
	errs    map[DocumentID]error
}

func (f *fakeTablet) List(context.Context) (Listing, error) { return f.listing, nil }

func (f *fakeTablet) Package(_ context.Context, doc Document, w io.Writer) error {
	if _, err := io.WriteString(w, strings.TrimSuffix(doc.Fingerprint, " touched")); err != nil {
		return err
	}
	return f.errs[doc.ID]
}

// fakeCloud is a Destination that remembers what it stored.
type fakeCloud struct {
	files map[DocumentID]string
	calls []string
	errs  map[DocumentID]error
}

func (f *fakeCloud) do(action string, doc Document) error {
	f.calls = append(f.calls, action+" "+string(doc.ID))
	return f.errs[doc.ID]
}

func (f *fakeCloud) Put(_ context.Context, doc Document, archive Archive) error {
	if err := f.do("put", doc); err != nil {
		return err
	}
	content, err := io.ReadAll(archive.Content)
	if err != nil {
		return err
	}
	if int64(len(content)) != archive.Size {
		return fmt.Errorf("size is %d, content has %d bytes", archive.Size, len(content))
	}
	f.files[doc.ID] = place(doc) + "=" + string(content)
	return nil
}

func (f *fakeCloud) Move(_ context.Context, doc Document) error {
	if err := f.do("move", doc); err != nil {
		return err
	}
	old, found := f.files[doc.ID]
	if !found {
		return ErrUnknownDocument
	}
	_, content, _ := strings.Cut(old, "=")
	f.files[doc.ID] = place(doc) + "=" + content
	return nil
}

func (f *fakeCloud) Retire(_ context.Context, doc Document) error {
	return f.do("retire", doc)
}

func place(doc Document) string {
	return strings.Join(append(slices.Clone(doc.Path), doc.Name), "/")
}

type memoryStore struct{ state State }

func (m *memoryStore) Load() (State, error) {
	return m.state.clone(), nil
}

func (m *memoryStore) Save(state State) error {
	m.state = state.clone()
	return nil
}

func (s State) clone() State {
	return State{Documents: maps.Clone(s.Documents), LastRun: s.LastRun, Troubles: maps.Clone(s.Troubles)}
}

type fixture struct {
	*testing.T
	tablet *fakeTablet
	cloud  *fakeCloud
	store  *memoryStore
	runner *Runner
	dir    string
}

func newFixture(t *testing.T, docs ...Document) *fixture {
	f := &fixture{
		T:      t,
		tablet: &fakeTablet{listing: Listing{Documents: docs}, errs: map[DocumentID]error{}},
		cloud:  &fakeCloud{files: map[DocumentID]string{}, errs: map[DocumentID]error{}},
		store:  &memoryStore{state: State{Documents: map[DocumentID]Record{}}},
		dir:    t.TempDir(),
	}
	f.runner = NewRunner(f.tablet, f.cloud, f.store, f.dir, slog.New(slog.DiscardHandler))
	f.runner.now = func() time.Time { return now }
	return f
}

// run performs a run and returns its report and the calls to the cloud.
func (f *fixture) run(options Options) (Report, []string, error) {
	f.Helper()
	f.cloud.calls = nil
	report, err := f.runner.Run(f.Context(), options)

	entries, readErr := os.ReadDir(f.dir)
	if readErr != nil {
		f.Fatal(readErr)
	}
	if len(entries) != 0 {
		f.Errorf("%d temporary files were left behind", len(entries))
	}
	return report, f.cloud.calls, err
}

// expect performs a run that must succeed with this report and these calls.
func (f *fixture) expect(options Options, want Report, calls ...string) {
	f.Helper()
	got, gotCalls, err := f.run(options)
	if err != nil {
		f.Fatalf("Run() error = %v", err)
	}
	if got != want {
		f.Errorf("report = %+v, want %+v", got, want)
	}
	if !slices.Equal(gotCalls, calls) {
		f.Errorf("calls = %q, want %q", gotCalls, calls)
	}
}

func doc(id, fingerprint string) Document {
	return Document{
		ID: DocumentID(id), Name: "Doc " + id, Fingerprint: fingerprint,
		ModTime: now.Add(-time.Hour), Size: int64(len(fingerprint)),
	}
}

func many(n int) []Document {
	var docs []Document
	for i := range n {
		docs = append(docs, doc(fmt.Sprintf("d%02d", i), "ink"))
	}
	return docs
}

func TestRunUploadsOnlyWhatChanged(t *testing.T) {
	f := newFixture(t, doc("a", "one"), doc("b", "two"))
	f.expect(Options{}, Report{Uploaded: 2, Bytes: 6}, "put a", "put b")

	f.expect(Options{}, Report{Unchanged: 2})

	f.tablet.listing.Documents[1].Fingerprint = "two, edited"
	f.expect(Options{}, Report{Uploaded: 1, Unchanged: 1, Bytes: 11}, "put b")
	if got := f.cloud.files["b"]; got != "Doc b=two, edited" {
		t.Errorf("cloud has %q", got)
	}
}

func TestRunSkipsUploadWhenContentIsTheSame(t *testing.T) {
	f := newFixture(t, doc("a", "one"))
	f.expect(Options{}, Report{Uploaded: 1, Bytes: 3}, "put a")

	f.tablet.listing.Documents[0].Fingerprint = "one touched"
	f.expect(Options{}, Report{Unchanged: 1})
	if got := f.store.state.Documents["a"].Fingerprint; got != "one touched" {
		t.Errorf("saved fingerprint = %q; the document would be packaged every time", got)
	}
}

func TestRunMovesWithoutUploading(t *testing.T) {
	f := newFixture(t, doc("a", "one"))
	f.expect(Options{}, Report{Uploaded: 1, Bytes: 3}, "put a")

	f.tablet.listing.Documents[0].Name = "Renamed"
	f.tablet.listing.Documents[0].Path = []string{"Work"}
	f.expect(Options{}, Report{Moved: 1}, "move a")
	if got := f.cloud.files["a"]; got != "Work/Renamed=one" {
		t.Errorf("cloud has %q", got)
	}
	f.expect(Options{}, Report{Unchanged: 1})
}

func TestRunUploadsAgainIfTheBackupIsGone(t *testing.T) {
	f := newFixture(t, doc("a", "one"))
	f.expect(Options{}, Report{Uploaded: 1, Bytes: 3}, "put a")
	delete(f.cloud.files, "a")

	f.tablet.listing.Documents[0].Name = "Renamed"
	f.expect(Options{}, Report{Uploaded: 1, Bytes: 3}, "move a", "put a")
}

func TestRunRetiresDeletedDocuments(t *testing.T) {
	f := newFixture(t, doc("a", "one"), doc("b", "two"))
	f.expect(Options{}, Report{Uploaded: 2, Bytes: 6}, "put a", "put b")
	both := f.tablet.listing.Documents

	f.tablet.listing.Documents = both[:1]
	f.expect(Options{}, Report{Unchanged: 1, Retired: 1}, "retire b")
	f.expect(Options{}, Report{Unchanged: 1})

	// Recovered from the trash.
	f.tablet.listing.Documents = both
	f.expect(Options{}, Report{Unchanged: 1, Moved: 1}, "move b")
}

func TestRunDoesNotRetireUnreadableDocuments(t *testing.T) {
	f := newFixture(t, doc("a", "one"), doc("b", "two"))
	f.expect(Options{}, Report{Uploaded: 2, Bytes: 6}, "put a", "put b")

	f.tablet.listing = Listing{Documents: f.tablet.listing.Documents[:1], Unreadable: []DocumentID{"b"}}
	f.expect(Options{}, Report{Unchanged: 1})
}

func TestRunAsksBeforeRetiringMany(t *testing.T) {
	f := newFixture(t, many(12)...)
	if _, _, err := f.run(Options{}); err != nil {
		t.Fatal(err)
	}

	f.tablet.listing.Documents = nil
	f.expect(Options{}, Report{Missing: 12})

	report, _, err := f.run(Options{RetireAll: true})
	if err != nil || report.Retired != 12 {
		t.Errorf("report = %+v, error = %v, want 12 retired", report, err)
	}
}

func TestSuspicious(t *testing.T) {
	tests := []struct {
		missing, active int
		want            bool
	}{
		{0, 0, false}, {1, 1, false}, {2, 4, false}, {3, 4, true}, {3, 100, false}, {10, 1000, false}, {11, 1000, true},
	}
	for _, tt := range tests {
		if got := suspicious(tt.missing, tt.active); got != tt.want {
			t.Errorf("suspicious(%d, %d) = %t, want %t", tt.missing, tt.active, got, tt.want)
		}
	}
}

func TestRunPostpones(t *testing.T) {
	recent, large := doc("recent", "one"), doc("large", "two")
	recent.ModTime = now.Add(-time.Minute)
	large.Size = 11 << 20
	f := newFixture(t, recent, large, doc("ready", "three"))

	f.expect(Options{QuietTime: 2 * time.Minute, MaxSize: 10 << 20},
		Report{Uploaded: 1, Postponed: 2, Bytes: 5}, "put ready")
	f.expect(Options{}, Report{Uploaded: 2, Unchanged: 1, Bytes: 6}, "put recent", "put large")
}

func TestRunPostponesWhatDoesNotFitInTheTimeLimit(t *testing.T) {
	f := newFixture(t, many(3)...)
	clock := now
	f.runner.now = func() time.Time {
		clock = clock.Add(time.Minute)
		return clock
	}
	report, _, err := f.run(Options{TimeLimit: 3 * time.Minute})
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if report.Uploaded == 0 || report.Postponed == 0 || report.Uploaded+report.Postponed != 3 {
		t.Errorf("report = %+v, want part uploaded and part postponed", report)
	}
}

func TestRunPostponesDocumentsBeingEdited(t *testing.T) {
	f := newFixture(t, doc("a", "one"))
	f.tablet.errs["a"] = fmt.Errorf("package: %w", ErrChanged)
	f.expect(Options{}, Report{Postponed: 1})
}

func TestRunStartsWithTheLatestWork(t *testing.T) {
	older, newer := doc("older", "one"), doc("newer", "two")
	newer.ModTime = older.ModTime.Add(time.Minute)
	f := newFixture(t, older, newer)
	f.expect(Options{}, Report{Uploaded: 2, Bytes: 6}, "put newer", "put older")
}

func TestRunOnlyOneDocument(t *testing.T) {
	f := newFixture(t, doc("a", "one"), doc("b", "two"))
	f.expect(Options{}, Report{Uploaded: 2, Bytes: 6}, "put a", "put b")

	f.tablet.listing.Documents = []Document{doc("a", "edited")}
	f.expect(Options{Only: "a"}, Report{Uploaded: 1, Bytes: 6}, "put a")
}

func TestRunContinuesAfterOneFailure(t *testing.T) {
	f := newFixture(t, doc("a", "one"), doc("b", "two"))
	f.cloud.errs["a"] = errFailed
	f.expect(Options{}, Report{Uploaded: 1, Failed: 1, Bytes: 3}, "put a", "put b")
	if got := f.store.state.LastRun.Failures; got != 0 {
		t.Errorf("Failures = %d, want 0: one document must not delay the others", got)
	}
	if got := f.store.state.Troubles["a"].Failures; got != 1 {
		t.Errorf("failures of the document = %d, want 1", got)
	}

	delete(f.cloud.errs, "a")
	f.expect(Options{}, Report{Uploaded: 1, Unchanged: 1, Bytes: 3}, "put a")
	if got := len(f.store.state.Troubles); got != 0 {
		t.Errorf("%d documents in trouble after a good run, want 0", got)
	}
}

func TestRunStopsWhenTheCloudIsUnavailable(t *testing.T) {
	f := newFixture(t, doc("a", "one"), doc("b", "two"), doc("c", "three"))
	f.cloud.errs["b"] = fmt.Errorf("connection lost: %w", ErrUnavailable)

	report, calls, err := f.run(Options{})

	if !errors.Is(err, ErrUnavailable) {
		t.Errorf("Run() error = %v, want %v", err, ErrUnavailable)
	}
	if want := []string{"put a", "put b"}; !slices.Equal(calls, want) {
		t.Errorf("calls = %q, want %q", calls, want)
	}
	if report.Uploaded != 1 || f.store.state.Documents["a"].SHA256 == "" {
		t.Errorf("report = %+v; the finished document must be remembered", report)
	}
}

func TestRunStopsAfterManyFailures(t *testing.T) {
	f := newFixture(t, many(9)...)
	for _, d := range f.tablet.listing.Documents {
		f.cloud.errs[d.ID] = errFailed
	}
	report, _, err := f.run(Options{})
	if err == nil || report.Failed != maxFailuresInARow {
		t.Errorf("report = %+v, error = %v, want %d failures and an error", report, err, maxFailuresInARow)
	}
}

func TestRunTriesLargeDocumentsOnce(t *testing.T) {
	f := newFixture(t, doc("a", "one"))
	f.cloud.errs["a"] = ErrTooLarge
	f.expect(Options{}, Report{TooLarge: 1}, "put a")
	f.expect(Options{}, Report{TooLarge: 1})

	delete(f.cloud.errs, "a")
	f.tablet.listing.Documents[0].Fingerprint = "smaller"
	f.expect(Options{}, Report{Uploaded: 1, Bytes: 7}, "put a")
}

func TestRunCanceled(t *testing.T) {
	f := newFixture(t, doc("a", "one"))
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	f.tablet.errs["a"] = context.Canceled

	if _, err := f.runner.Run(ctx, Options{}); !errors.Is(err, context.Canceled) {
		t.Errorf("Run() error = %v, want %v", err, context.Canceled)
	}
}

func TestRunStopsWritingAtTheSizeLimit(t *testing.T) {
	f := newFixture(t, doc("small", "12345678"), doc("large", "123456789"))
	f.runner.maxArchive = 8

	f.expect(Options{}, Report{Uploaded: 1, TooLarge: 1, Bytes: 8}, "put small")
	f.expect(Options{}, Report{Unchanged: 1, TooLarge: 1})
}

func TestLimitedWriterNeverWritesMore(t *testing.T) {
	var written strings.Builder
	w := &limitedWriter{w: &written, left: 5}
	for _, part := range []string{"123", "456", "45"} {
		_, err := io.WriteString(w, part)
		if tooLarge := part == "456"; errors.Is(err, ErrTooLarge) != tooLarge {
			t.Errorf("Write(%q) error = %v", part, err)
		}
	}
	if got := written.String(); got != "12345" {
		t.Errorf("wrote %q, want 12345", got)
	}
}

func TestRunReachesGoodDocumentsBehindBadOnes(t *testing.T) {
	for name, problem := range map[string]error{"failure": errFailed, "lost connection": ErrUnavailable} {
		t.Run(name, func(t *testing.T) {
			docs := many(4)
			docs[3].ModTime = now.Add(-24 * time.Hour) // The bad ones are newer.
			f := newFixture(t, docs...)
			for _, bad := range docs[:3] {
				f.cloud.errs[bad.ID] = problem
			}
			for range 4 {
				f.run(Options{})
			}
			if _, saved := f.cloud.files[docs[3].ID]; !saved {
				t.Error("the good document was never backed up")
			}
		})
	}
}

func TestRunWaitsBeforeTryingABadDocumentAgain(t *testing.T) {
	f := newFixture(t, doc("a", "one"))
	f.cloud.errs["a"] = errFailed
	automatic := Options{RespectWaits: true}
	for range 3 {
		f.expect(automatic, Report{Failed: 1}, "put a")
	}
	f.expect(automatic, Report{Postponed: 1})

	f.runner.now = func() time.Time { return now.Add(30 * time.Minute) }
	f.expect(automatic, Report{Failed: 1}, "put a")
	f.expect(Options{}, Report{Failed: 1}, "put a") // Asked for by the owner.
}

func TestRunSendsRefusedDocumentsOnce(t *testing.T) {
	f := newFixture(t, doc("a", "one"), doc("b", "two"))
	f.cloud.errs["a"] = fmt.Errorf("receiver: %w", ErrRefused)
	f.expect(Options{}, Report{Refused: 1, Uploaded: 1, Bytes: 3}, "put a", "put b")
	f.expect(Options{}, Report{Refused: 1, Unchanged: 1})

	delete(f.cloud.errs, "a")
	f.tablet.listing.Documents[0].Name = "Renamed"
	f.expect(Options{}, Report{Uploaded: 1, Unchanged: 1, Bytes: 3}, "put a")
}

func TestRunBacksUpDocumentsFromTheFuture(t *testing.T) {
	future := doc("a", "one")
	future.ModTime = now.Add(365 * 24 * time.Hour)
	f := newFixture(t, future)
	f.expect(Options{QuietTime: 2 * time.Minute}, Report{Uploaded: 1, Bytes: 3}, "put a")
}
