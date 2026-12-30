// Package schedule runs backups automatically with systemd.
//
// The units go to a folder that the system empties when it restarts. Nothing is
// installed permanently, so turning the tablet off and on undoes everything.
package schedule

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"text/template"
)

// UnitDir holds units that disappear when the tablet restarts.
const UnitDir = "/run/systemd/system"

const (
	backupUnit = "inktocloud.service"
	timerUnit  = "inktocloud.timer"
	checkUnit  = "inktocloud-check.service"
)

var (
	//go:embed service.ini
	serviceText string
	//go:embed timer.ini
	timerText string

	serviceTemplate = template.Must(template.New("service").Parse(serviceText))
)

// Commander runs a system command and returns what it printed.
type Commander func(ctx context.Context, name string, args ...string) (string, error)

// Exec is the Commander for real use.
func Exec(ctx context.Context, name string, args ...string) (string, error) {
	output, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
	return strings.TrimSpace(string(output)), err
}

// Scheduler turns automatic backups on and off.
type Scheduler struct {
	unitDir string
	run     Commander
}

// New returns a Scheduler that writes units to unitDir.
func New(unitDir string, run Commander) *Scheduler {
	return &Scheduler{unitDir: unitDir, run: run}
}

// Settings describe what to run.
type Settings struct {
	// Program is the path of this program.
	Program string
	// Args are the arguments for every automatic run.
	Args []string
	// DataDir is the only folder the program may change.
	DataDir string
}

type service struct {
	Description string
	Command     string
	DataDir     string
}

// Start turns automatic backups on until the tablet restarts.
//
// First it runs the "check" command with the same protections. If the system
// does not apply them, nothing is left running.
func (s *Scheduler) Start(ctx context.Context, settings Settings) (err error) {
	for _, value := range append([]string{settings.Program, settings.DataDir}, settings.Args...) {
		if strings.ContainsAny(value, " \t\n\"'\\%$;") {
			return errors.New("schedule: paths must not contain spaces or special characters")
		}
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, s.Stop(context.WithoutCancel(ctx)))
		}
	}()

	units := map[string]service{
		checkUnit:  {"InkToCloud protection check", settings.Program + " check", settings.DataDir},
		backupUnit: {"InkToCloud backup", strings.Join(append([]string{settings.Program}, settings.Args...), " "), settings.DataDir},
	}
	for name, unit := range units {
		var text bytes.Buffer
		if err := serviceTemplate.Execute(&text, unit); err != nil {
			return fmt.Errorf("schedule: %w", err)
		}
		if err := os.WriteFile(filepath.Join(s.unitDir, name), text.Bytes(), 0o644); err != nil {
			return fmt.Errorf("schedule: %w", err)
		}
	}
	if err := os.WriteFile(filepath.Join(s.unitDir, timerUnit), []byte(timerText), 0o644); err != nil {
		return fmt.Errorf("schedule: %w", err)
	}

	if err := s.systemctl(ctx, "daemon-reload"); err != nil {
		return err
	}
	if err := s.systemctl(ctx, "start", checkUnit); err != nil {
		log, _ := s.run(ctx, "journalctl", "--unit", checkUnit, "--lines", "5", "--no-pager", "--output", "cat")
		return fmt.Errorf("schedule: the protections could not be confirmed, so nothing was scheduled:\n%s", log)
	}
	return s.systemctl(ctx, "start", timerUnit)
}

// Stop turns automatic backups off. It does nothing if they are not on.
func (s *Scheduler) Stop(ctx context.Context) error {
	if !s.exists() {
		return nil
	}
	err := s.systemctl(ctx, "stop", timerUnit, backupUnit, checkUnit)
	for _, name := range []string{timerUnit, backupUnit, checkUnit} {
		if removeErr := os.Remove(filepath.Join(s.unitDir, name)); !errors.Is(removeErr, fs.ErrNotExist) {
			err = errors.Join(err, removeErr)
		}
	}
	return errors.Join(err, s.systemctl(ctx, "daemon-reload"))
}

// Active reports whether automatic backups are on.
func (s *Scheduler) Active(ctx context.Context) bool {
	_, err := s.run(ctx, "systemctl", "is-active", "--quiet", timerUnit)
	return err == nil
}

func (s *Scheduler) exists() bool {
	for _, name := range []string{timerUnit, backupUnit, checkUnit} {
		if _, err := os.Stat(filepath.Join(s.unitDir, name)); err == nil {
			return true
		}
	}
	return false
}

func (s *Scheduler) systemctl(ctx context.Context, args ...string) error {
	if output, err := s.run(ctx, "systemctl", args...); err != nil {
		return fmt.Errorf("systemctl %s: %w: %s", args[0], err, output)
	}
	return nil
}
