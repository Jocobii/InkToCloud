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
	"time"

	"github.com/Jocobii/InkToCloud/internal/backup"
	"github.com/Jocobii/InkToCloud/internal/config"
	"github.com/Jocobii/InkToCloud/internal/device"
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
	connected := filepath.Join(t.TempDir(), "config.json")
	if err := config.Save(connected, config.Config{ReceiverURL: "http://127.0.0.1:1", Key: "key"}); err != nil {
		t.Fatal(err)
	}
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
		{"options that conflict", []string{"run", "--auto", "--only", "Diary"}, "", exitUsage, "cannot be combined"},
		{"permanent schedule", []string{"schedule"}, "", exitUsage, "--until-restart"},
		{"automatic run without protections", []string{"run", "--auto", "--source", dir}, "", exitFailed, "not protected"},
		{"no measurements", []string{"measurements", "--data", missing}, "", exitFailed, "no measurements"},
		{"not connected", []string{"run", "--only", "Diary", "--config", missing}, "", exitFailed, "not connected"},
		{"wrong address", []string{"connect", "--config", missing}, "https://example.com\n", exitFailed, "not a web app URL"},
		{"no code", []string{"connect", "--config", missing}, "https://script.google.com/macros/s/AKfy/exec\n", exitFailed, "the code is missing"},
		{"data inside the notes", []string{"run", "--config", connected, "--source", dir, "--data", dir + "/data"}, "", exitFailed, "inside the notes"},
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

func TestReasonToWait(t *testing.T) {
	now := time.Date(2026, 12, 30, 8, 0, 0, 0, time.UTC)
	failing := backup.LastRun{Finished: now.Add(-10 * time.Minute), Failures: 3}
	future := backup.LastRun{Finished: now.Add(time.Hour), Failures: 3}
	tests := []struct {
		name  string
		power device.Power
		last  backup.LastRun
		want  string
	}{
		{"ready", device.Power{Percent: 30}, backup.LastRun{}, ""},
		{"low battery", device.Power{Percent: 29}, backup.LastRun{}, "battery"},
		{"low battery but charging", device.Power{Percent: 5, Charging: true}, backup.LastRun{}, ""},
		{"several failures", device.Power{Percent: 90}, failing, "failures"},
		{"clock was corrected", device.Power{Percent: 90}, future, ""},
	}
	for _, tt := range tests {
		got := reasonToWait(tt.power, tt.last, now)
		if (got == "") != (tt.want == "") || !strings.Contains(got, tt.want) {
			t.Errorf("%s: reasonToWait() = %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestStatusBeforeTheFirstBackup(t *testing.T) {
	var stdout, stderr bytes.Buffer
	dir := t.TempDir()
	args := []string{"status", "--data", dir, "--config", filepath.Join(dir, "config.json")}
	if code := run(t.Context(), args, console{out: &stdout, err: &stderr}); code != exitOK {
		t.Fatalf("run() = %d; stderr: %s", code, stderr.String())
	}
	for _, want := range []string{"Connected: no", "Automatic backups: off", "Last backup: never"} {
		if !strings.Contains(stderr.String(), want) {
			t.Errorf("status = %q, want it to contain %q", stderr.String(), want)
		}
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

func TestCleanTempRemovesOnlyArchives(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"archive-1", "archive-2", "mine.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := cleanTemp(dir); err != nil {
		t.Fatal(err)
	}
	left, err := os.ReadDir(dir)
	if err != nil || len(left) != 1 || left[0].Name() != "mine.txt" {
		t.Errorf("left = %v (error %v), want only mine.txt", left, err)
	}
}

func TestWaitUntil(t *testing.T) {
	calls := 0
	connectsLater := func() bool { calls++; return calls == 3 }
	if !waitUntil(t.Context(), connectsLater, time.Minute, time.Millisecond) {
		t.Error("waitUntil() = false, want true once ready")
	}
	never := func() bool { return false }
	if waitUntil(t.Context(), never, 5*time.Millisecond, time.Millisecond) {
		t.Error("waitUntil() = true, want false when it is never ready")
	}
}
