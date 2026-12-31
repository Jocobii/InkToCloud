package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/Jocobii/InkToCloud/internal/backup"
	"github.com/Jocobii/InkToCloud/internal/device"
	"github.com/Jocobii/InkToCloud/internal/measure"
	"github.com/Jocobii/InkToCloud/internal/store"
)

// Limits for automatic runs. docs/technical/architecture.md explains them.
const (
	minBattery        = 30 // Percent.
	quietTime         = 2 * time.Minute
	maxSizeOnBattery  = 10 << 20
	autoTimeLimit     = 4 * time.Minute
	maxProtectedLimit = 64 << 20

	// connectionPatience is how long to wait for the Wi-Fi, which takes a moment
	// to connect when the tablet wakes up.
	connectionPatience = time.Minute
)

// backUpAutomatically backs up if the moment is right.
func backUpAutomatically(ctx context.Context, where *places, measured bool, c console) error {
	if err := checkProtections(where); err != nil {
		return err
	}
	power, err := device.ReadPower(os.DirFS(device.PowerDir))
	if err != nil {
		return err
	}

	report, err := backUpIfReady(ctx, where, power, c)
	if measured {
		err = errors.Join(err, saveMeasurement(where, measure.ModeBackup, power, report.Uploaded))
	}
	return err
}

func backUpIfReady(ctx context.Context, where *places, power device.Power, c console) (backup.Report, error) {
	settings, err := loadSettings(where.config)
	if err != nil {
		return backup.Report{}, err
	}
	state, err := store.NewFile(where.state(), settings.ReceiverURL).Load()
	if err != nil {
		return backup.Report{}, err
	}
	reason := reasonToWait(power, state.LastRun, time.Now())
	if reason == "" && !waitUntil(ctx, isOnline, connectionPatience, 2*time.Second) {
		reason = "there is no Wi-Fi connection"
	}
	if reason != "" {
		return backup.Report{}, fmt.Errorf("%w: %s", errConditions, reason)
	}

	options := backup.Options{QuietTime: quietTime, TimeLimit: autoTimeLimit, RespectWaits: true}
	if !power.Charging {
		options.MaxSize = maxSizeOnBattery
	}
	report, err := runBackup(ctx, where, settings, "", options, connectionPatience, c)
	printReport(c, report)
	return report, err
}

// reasonToWait returns why an automatic run should not start now, or "".
func reasonToWait(power device.Power, last backup.LastRun, now time.Time) string {
	switch elapsed := now.Sub(last.Finished); {
	case power.Percent < minBattery && !power.Charging:
		return fmt.Sprintf("the battery is at %d%%", power.Percent)
	// A negative time means that the clock was corrected.
	case elapsed >= 0 && elapsed < last.Wait():
		return "waiting longer after several failures"
	}
	return ""
}

// waitUntil calls ready every interval until it returns true. It returns false if
// that does not happen within patience.
func waitUntil(ctx context.Context, ready func() bool, patience, interval time.Duration) bool {
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for !ready() {
		select {
		case <-ctx.Done():
			return false
		case <-ticker.C:
		}
	}
	return true
}

func isOnline() bool {
	routes, err := os.Open(device.RouteFile)
	if err != nil {
		return false
	}
	defer routes.Close()
	return device.HasDefaultRoute(routes)
}

// check confirms the protections. The schedule runs it before anything else.
func check(_ context.Context, args []string, c console) error {
	flags := flag.NewFlagSet("check", flag.ContinueOnError)
	where := addPlaces(flags)
	if err := parseFlags(flags, args, c); err != nil {
		return err
	}
	if err := checkProtections(where); err != nil {
		return err
	}
	if _, err := device.ReadPower(os.DirFS(device.PowerDir)); err != nil {
		return err
	}
	fmt.Fprintln(c.err, "The system protects the notes and limits memory.")
	return nil
}

// checkProtections makes sure that the system keeps this program away from the
// notes and limits its memory. Automatic runs refuse to work without this.
func checkProtections(where *places) error {
	if !device.IsReadOnly(where.source) {
		return errors.New("the notes folder is not protected against changes; use inktocloud schedule")
	}
	exposed, err := device.HasStorageDevices(os.DirFS("/dev"))
	if err != nil {
		return err
	}
	if exposed {
		return errors.New("the tablet's storage is not protected against direct changes")
	}
	limit, err := device.MemoryLimit(os.DirFS("/"))
	if err != nil {
		return err
	}
	if limit == 0 || limit > maxProtectedLimit {
		return errors.New("the system does not limit this program's memory")
	}
	return nil
}
