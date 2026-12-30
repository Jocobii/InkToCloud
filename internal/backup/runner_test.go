package backup

import (
	"context"
	"errors"
	"io"
	"os"
	"testing"
)

type fakeSource struct {
	content string
	err     error
}

func (s fakeSource) Package(_ context.Context, _ Document, w io.Writer) error {
	if _, err := io.WriteString(w, s.content); err != nil {
		return err
	}
	return s.err
}

type fakeDestination struct {
	err     error
	calls   int
	doc     Document
	content string
	archive Archive
}

func (d *fakeDestination) Put(_ context.Context, doc Document, archive Archive) error {
	d.calls++
	content, err := io.ReadAll(archive.Content)
	if err != nil {
		return err
	}
	d.doc, d.content, d.archive = doc, string(content), archive
	return d.err
}

func checkEmpty(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("%d temporary files were left behind", len(entries))
	}
}

func TestRunnerBackUp(t *testing.T) {
	dir := t.TempDir()
	destination := &fakeDestination{}
	runner := NewRunner(fakeSource{content: "ink"}, destination, dir)

	size, err := runner.BackUp(t.Context(), Document{ID: "a", Name: "Journal"})
	if err != nil {
		t.Fatalf("BackUp() error = %v", err)
	}

	const inkSHA256 = "b728b7e775f708faf513b988271e39176d3efb8efcb6523124e0592d7c7b4165"
	if size != 3 || destination.archive.Size != 3 {
		t.Errorf("size = %d, sent size = %d, want 3", size, destination.archive.Size)
	}
	if destination.content != "ink" || destination.doc.ID != "a" {
		t.Errorf("sent %q for document %q", destination.content, destination.doc.ID)
	}
	if destination.archive.SHA256 != inkSHA256 {
		t.Errorf("SHA256 = %s, want %s", destination.archive.SHA256, inkSHA256)
	}
	checkEmpty(t, dir)
}

func TestRunnerBackUpErrors(t *testing.T) {
	errFailed := errors.New("failed")
	tests := []struct {
		name        string
		source      fakeSource
		destination *fakeDestination
		wantCalls   int
	}{
		{"packaging fails", fakeSource{content: "half", err: errFailed}, &fakeDestination{}, 0},
		{"storing fails", fakeSource{content: "ink"}, &fakeDestination{err: errFailed}, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()

			_, err := NewRunner(tt.source, tt.destination, dir).BackUp(t.Context(), Document{ID: "a"})

			if !errors.Is(err, errFailed) {
				t.Errorf("BackUp() error = %v, want %v", err, errFailed)
			}
			if tt.destination.calls != tt.wantCalls {
				t.Errorf("destination was called %d times, want %d", tt.destination.calls, tt.wantCalls)
			}
			checkEmpty(t, dir)
		})
	}
}
