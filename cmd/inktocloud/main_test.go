package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

// notesFolder returns a folder with one notebook called "Diary" and two called
// "Twin".
func notesFolder(t *testing.T) string {
	t.Helper()
	metadata := func(name string) *fstest.MapFile {
		return &fstest.MapFile{Data: []byte(`{"visibleName":"` + name + `","type":"DocumentType","parent":""}`)}
	}
	dir := t.TempDir()
	if err := os.CopyFS(dir, fstest.MapFS{
		"a.metadata": metadata("Diary"),
		"a/page1.rm": {Data: []byte("ink")},
		"b.metadata": metadata("Twin"),
		"c.metadata": metadata("Twin"),
	}); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestRunExport(t *testing.T) {
	var stdout, stderr bytes.Buffer
	args := []string{"export", "--name", "Diary", "--source", notesFolder(t)}

	if code := run(t.Context(), args, console{out: &stdout, err: &stderr}); code != exitOK {
		t.Fatalf("run() = %d, want %d; stderr: %s", code, exitOK, stderr.String())
	}

	archive, err := zip.NewReader(bytes.NewReader(stdout.Bytes()), int64(stdout.Len()))
	if err != nil {
		t.Fatalf("output is not an archive: %v", err)
	}
	if got, want := len(archive.File), 2; got != want {
		t.Errorf("archive has %d files, want %d", got, want)
	}
	if want := fmt.Sprintf("%x", sha256.Sum256(stdout.Bytes())); !strings.Contains(stderr.String(), want) {
		t.Errorf("summary does not contain SHA-256 %s: %s", want, stderr.String())
	}
}

func TestRunErrors(t *testing.T) {
	dir := notesFolder(t)
	missing := filepath.Join(t.TempDir(), "config.json")
	tests := []struct {
		name     string
		args     []string
		input    string
		wantCode int
		wantText string
	}{
		{"no command", nil, "", exitUsage, "missing command"},
		{"unknown command", []string{"erase"}, "", exitUsage, "unknown command"},
		{"unknown flag", []string{"export", "--all"}, "", exitUsage, "not defined"},
		{"name without quotes", []string{"export", "--name", "My", "diary"}, "", exitUsage, `unexpected argument "diary"`},
		{"export without name", []string{"export"}, "", exitUsage, "--name is required"},
		{"no such document", []string{"export", "--name", "diary", "--source", dir}, "", exitFailed, "no document"},
		{"repeated name", []string{"export", "--name", "Twin", "--source", dir}, "", exitFailed, "2 documents"},
		{"no such folder", []string{"export", "--name", "Diary", "--source", dir + "/missing"}, "", exitFailed, "open notes folder"},
		{"run without name", []string{"run"}, "", exitUsage, "--only is required"},
		{"not connected", []string{"run", "--only", "Diary", "--config", missing}, "", exitFailed, "not connected"},
		{"wrong address", []string{"connect", "--config", missing}, "https://example.com\n", exitFailed, "not a web app URL"},
		{"no address", []string{"connect", "--config", missing}, "", exitFailed, "not a web app URL"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			c := console{in: strings.NewReader(tt.input), out: &stdout, err: &stderr}
			if code := run(t.Context(), tt.args, c); code != tt.wantCode {
				t.Errorf("run() = %d, want %d", code, tt.wantCode)
			}
			if !strings.Contains(stderr.String(), tt.wantText) {
				t.Errorf("stderr = %q, want it to contain %q", stderr.String(), tt.wantText)
			}
			if stdout.Len() != 0 {
				t.Errorf("wrote %d bytes to stdout, want none", stdout.Len())
			}
		})
	}
}

func TestNewKey(t *testing.T) {
	first, second := newKey(), newKey()
	if len(first) != 64 {
		t.Errorf("key has %d characters, want 64", len(first))
	}
	if first == second {
		t.Error("two keys are the same")
	}
}

func TestRunHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run(t.Context(), []string{"--help"}, console{out: &stdout, err: &stderr}); code != exitOK {
		t.Errorf("run() = %d, want %d", code, exitOK)
	}
	if !strings.Contains(stdout.String(), "Usage:") {
		t.Errorf("stdout = %q, want usage", stdout.String())
	}
}
