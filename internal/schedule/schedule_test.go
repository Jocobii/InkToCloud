package schedule

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var settings = Settings{
	Program: "/home/root/inktocloud",
	Args:    []string{"run", "--auto"},
	DataDir: "/home/root/.local/share/inktocloud",
}

// fakeSystem records commands and fails the one that contains failOn.
type fakeSystem struct {
	commands []string
	failOn   string
}

func (f *fakeSystem) run(_ context.Context, name string, args ...string) (string, error) {
	command := strings.Join(append([]string{name}, args...), " ")
	f.commands = append(f.commands, command)
	if f.failOn != "" && strings.Contains(command, f.failOn) {
		return "", errors.New("exit status 1")
	}
	if name == "journalctl" {
		return "notes can be changed", nil
	}
	return "", nil
}

func units(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func TestStartAndStop(t *testing.T) {
	dir, system := t.TempDir(), &fakeSystem{}
	scheduler := New(dir, system.run)

	if err := scheduler.Start(t.Context(), settings); err != nil {
		t.Fatalf("Start() error = %v", err)
	}

	want := []string{
		"systemctl daemon-reload",
		"systemctl start inktocloud-check.service",
		"systemctl start inktocloud.timer",
	}
	if !slices.Equal(system.commands, want) {
		t.Errorf("commands = %q, want %q", system.commands, want)
	}
	text, err := os.ReadFile(filepath.Join(dir, backupUnit))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{
		"ExecStart=/home/root/inktocloud run --auto\n",
		"ReadWritePaths=/home/root/.local/share/inktocloud\n",
		"ProtectHome=read-only\n",
		"MemoryMax=64M\n",
		"PrivateDevices=yes\n",
		"RestrictAddressFamilies=AF_INET AF_INET6\n",
	} {
		if !strings.Contains(string(text), line) {
			t.Errorf("service does not contain %q", line)
		}
	}

	timer, err := os.ReadFile(filepath.Join(dir, timerUnit))
	if err != nil {
		t.Fatal(err)
	}
	// A run missed while asleep only starts on waking up if it follows the clock.
	for _, line := range []string{"OnActiveSec=1s\n", "OnCalendar=*:0/15\n", "WakeSystem=false\n"} {
		if !strings.Contains(string(timer), line) {
			t.Errorf("timer does not contain %q", line)
		}
	}

	if err := scheduler.Stop(t.Context()); err != nil {
		t.Fatalf("Stop() error = %v", err)
	}
	if left := units(t, dir); len(left) != 0 {
		t.Errorf("units left behind: %q", left)
	}
}

func TestStartLeavesNothingWithoutProtections(t *testing.T) {
	dir, system := t.TempDir(), &fakeSystem{failOn: "start " + checkUnit}

	err := New(dir, system.run).Start(t.Context(), settings)

	if err == nil || !strings.Contains(err.Error(), "notes can be changed") {
		t.Errorf("Start() error = %v, want one with the reason", err)
	}
	if slices.Contains(system.commands, "systemctl start "+timerUnit) {
		t.Error("the timer was started")
	}
	if left := units(t, dir); len(left) != 0 {
		t.Errorf("units left behind: %q", left)
	}
}

func TestStartRefusesUnsafePaths(t *testing.T) {
	system := &fakeSystem{}
	unsafe := settings
	unsafe.Program = "/home/root/my program"
	if err := New(t.TempDir(), system.run).Start(t.Context(), unsafe); err == nil || len(system.commands) != 0 {
		t.Errorf("Start() error = %v, commands = %q", err, system.commands)
	}
}

func TestStopWithoutScheduleDoesNothing(t *testing.T) {
	system := &fakeSystem{}
	if err := New(t.TempDir(), system.run).Stop(t.Context()); err != nil || len(system.commands) != 0 {
		t.Errorf("Stop() error = %v, commands = %q", err, system.commands)
	}
}
