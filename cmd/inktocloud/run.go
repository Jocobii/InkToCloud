package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Jocobii/InkToCloud/internal/backup"
	"github.com/Jocobii/InkToCloud/internal/config"
	"github.com/Jocobii/InkToCloud/internal/device"
	"github.com/Jocobii/InkToCloud/internal/receiver"
	"github.com/Jocobii/InkToCloud/internal/store"
)

// minFreeSpace is left alone, so that a backup cannot fill the tablet.
const minFreeSpace = 500 << 20

// backUp sends to the receiver what changed since the last time.
func backUp(ctx context.Context, args []string, c console) error {
	flags := flag.NewFlagSet("run", flag.ContinueOnError)
	where := addPlaces(flags)
	only := flags.String("only", "", "exact name of the only document to back up")
	confirm := flags.Bool("confirm-missing", false, "set aside the backups of missing documents even if there are many")
	auto := flags.Bool("auto", false, "check the conditions first; used by the schedule")
	measured := flags.Bool("measure", false, "record battery, memory and processor use")
	if err := parseFlags(flags, args, c); err != nil {
		return err
	}
	if *only != "" && (*auto || *confirm) {
		return fmt.Errorf("%w: --only cannot be combined with --auto or --confirm-missing", errUsage)
	}

	if *auto {
		return backUpAutomatically(ctx, where, *measured, c)
	}
	settings, err := loadSettings(where.config)
	if err != nil {
		return err
	}
	report, err := runBackup(ctx, where, settings, *only, backup.Options{RetireAll: *confirm}, 0, c)
	printReport(c, report)
	fmt.Fprintf(c.err, "Peak memory: %s\n", formatBytes(int64(device.PeakMemory())))
	return err
}

// loadSettings reads how to reach the receiver.
func loadSettings(path string) (config.Config, error) {
	settings, err := config.Load(path)
	if errors.Is(err, fs.ErrNotExist) {
		return settings, errors.New("this tablet is not connected; run inktocloud connect")
	}
	return settings, err
}

// runBackup performs one run. If only is not empty, it names the only document
// to back up. patience is how long to keep trying to reach the receiver.
func runBackup(ctx context.Context, where *places, settings config.Config, only string, options backup.Options, patience time.Duration, c console) (report backup.Report, err error) {
	if err := checkDataDir(where); err != nil {
		return report, err
	}
	if err := os.MkdirAll(where.data, 0o700); err != nil {
		return report, fmt.Errorf("create data folder: %w", err)
	}

	lock, err := device.Lock(where.lock())
	if errors.Is(err, device.ErrLocked) {
		return report, fmt.Errorf("%w: %w", errConditions, err)
	}
	if err != nil {
		return report, err
	}
	defer func() { err = errors.Join(err, lock.Close()) }()

	// Only an interrupted run leaves files here, and none is running now.
	if err := cleanTemp(where.temp()); err != nil {
		return report, fmt.Errorf("prepare temporary folder: %w", err)
	}
	free, err := device.FreeSpace(where.temp())
	if err != nil {
		return report, err
	}
	if free < minFreeSpace {
		return report, fmt.Errorf("the tablet has only %s free; at least %s are needed", formatBytes(int64(free)), formatBytes(minFreeSpace))
	}

	library, closer, err := openLibrary(where.source, c)
	if err != nil {
		return report, err
	}
	defer func() { err = errors.Join(err, closer.Close()) }()

	if only != "" {
		doc, err := findByName(ctx, library, only)
		if err != nil {
			return report, err
		}
		options.Only = doc.ID
	}

	client := receiver.NewClient(settings.ReceiverURL, settings.Key, receiver.NewHTTPClient(patience))
	logger := slog.New(slog.NewTextHandler(c.err, nil))
	runner := backup.NewRunner(library, client, store.NewFile(where.state(), settings.ReceiverURL), where.temp(), logger)

	start := time.Now()
	report, err = runner.Run(ctx, options)
	fmt.Fprintf(c.err, "Finished in %.1f s\n", time.Since(start).Seconds())
	if err == nil && report.Failed > 0 {
		err = fmt.Errorf("%d documents could not be backed up; they will be tried again next time", report.Failed)
	}
	return report, err
}

// checkDataDir makes sure that the program's files stay out of the notes folder.
func checkDataDir(where *places) error {
	data, dataErr := filepath.Abs(where.data)
	source, sourceErr := filepath.Abs(where.source)
	if err := errors.Join(dataErr, sourceErr); err != nil {
		return err
	}
	inside, err := filepath.Rel(source, data)
	if err == nil && filepath.IsLocal(inside) {
		return errors.New("--data must not be inside the notes folder")
	}
	return nil
}

// cleanTemp creates dir if needed and removes unfinished archives. It leaves any
// other file alone, in case dir is not what it should be.
func cleanTemp(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), backup.TempPrefix) {
			err = errors.Join(err, os.Remove(filepath.Join(dir, entry.Name())))
		}
	}
	return err
}

// printReport lists what a run did.
func printReport(c console, r backup.Report) {
	if r.Uploaded > 0 {
		fmt.Fprintf(c.err, "Uploaded: %d (%s)\n", r.Uploaded, formatBytes(r.Bytes))
	}
	for _, line := range []struct {
		label string
		count int
	}{
		{"Renamed or moved", r.Moved},
		{"No longer on the tablet, set aside", r.Retired},
		{"Up to date", r.Unchanged},
		{"Left for later", r.Postponed},
		{"Too large to back up (over 35 MB)", r.TooLarge},
		{"Refused by the receiver", r.Refused},
		{"Failed", r.Failed},
	} {
		if line.count > 0 {
			fmt.Fprintf(c.err, "%s: %d\n", line.label, line.count)
		}
	}
	if r.Missing > 0 {
		fmt.Fprintf(c.err, "%d documents disappeared at once. If you deleted them, run: inktocloud run --confirm-missing\n", r.Missing)
	}
}

// formatBytes returns a size that is easy to read.
func formatBytes(n int64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KB", float64(n)/(1<<10))
	default:
		return fmt.Sprintf("%d bytes", n)
	}
}
