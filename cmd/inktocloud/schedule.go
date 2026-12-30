package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"time"

	"github.com/Jocobii/InkToCloud/internal/config"
	"github.com/Jocobii/InkToCloud/internal/device"
	"github.com/Jocobii/InkToCloud/internal/schedule"
	"github.com/Jocobii/InkToCloud/internal/store"
)

func newScheduler() *schedule.Scheduler {
	return schedule.New(schedule.UnitDir, schedule.Exec)
}

// startSchedule turns automatic backups on until the tablet restarts.
func startSchedule(ctx context.Context, args []string, c console) error {
	flags := flag.NewFlagSet("schedule", flag.ContinueOnError)
	untilRestart := flags.Bool("until-restart", false, "required: a permanent schedule is not available yet")
	measured := flags.Bool("measure", false, "record battery, memory and processor use")
	baseline := flags.Bool("baseline", false, "only record battery use, without backups")
	if err := parseFlags(flags, args, c); err != nil {
		return err
	}
	if !*untilRestart {
		return fmt.Errorf("%w: add --until-restart; a permanent schedule is not available yet", errUsage)
	}

	if _, err := config.Load(config.DefaultPath); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return errors.New("this tablet is not connected; run inktocloud connect")
		}
		return err
	}
	if err := os.MkdirAll(defaultDataDir, 0o700); err != nil {
		return fmt.Errorf("create data folder: %w", err)
	}
	program, err := os.Executable()
	if err != nil {
		return fmt.Errorf("find this program: %w", err)
	}

	command := []string{"run", "--auto"}
	if *measured {
		command = append(command, "--measure")
	}
	if *baseline {
		command = []string{"measure"}
	}
	settings := schedule.Settings{Program: program, Args: command, DataDir: defaultDataDir}
	if err := newScheduler().Start(ctx, settings); err != nil {
		return err
	}

	if *baseline {
		fmt.Fprintln(c.err, "Recording battery use every 15 minutes, without backups, until the tablet restarts.")
	} else {
		fmt.Fprintln(c.err, "Automatic backups are on until the tablet restarts. The first one starts now.")
	}
	return nil
}

func stopSchedule(ctx context.Context, args []string, c console) error {
	if err := parseFlags(flag.NewFlagSet("unschedule", flag.ContinueOnError), args, c); err != nil {
		return err
	}
	if err := newScheduler().Stop(ctx); err != nil {
		return err
	}
	fmt.Fprintln(c.err, "Automatic backups are off.")
	return nil
}

// disconnect removes the key from the tablet. Backups are kept.
func disconnect(ctx context.Context, args []string, c console) error {
	flags := flag.NewFlagSet("disconnect", flag.ContinueOnError)
	where := addPlaces(flags)
	if err := parseFlags(flags, args, c); err != nil {
		return err
	}
	if err := newScheduler().Stop(ctx); err != nil {
		return err
	}
	if err := os.Remove(where.config); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove the key: %w", err)
	}
	fmt.Fprintln(c.err, "Disconnected. Your backups are still in Drive.")
	return nil
}

func status(ctx context.Context, args []string, c console) error {
	flags := flag.NewFlagSet("status", flag.ContinueOnError)
	where := addPlaces(flags)
	if err := parseFlags(flags, args, c); err != nil {
		return err
	}

	connected := "yes"
	if _, err := config.Load(where.config); err != nil {
		connected = "no"
	}
	automatic := "off"
	if newScheduler().Active(ctx) {
		automatic = "on, until the tablet restarts"
	}
	fmt.Fprintf(c.err, "Connected: %s\nAutomatic backups: %s\n", connected, automatic)
	if power, err := device.ReadPower(os.DirFS(device.PowerDir)); err == nil {
		fmt.Fprintf(c.err, "Battery: %d%% (charging: %t)\n", power.Percent, power.Charging)
	}

	state, err := store.NewFile(where.state()).Load()
	if err != nil {
		return err
	}
	last := state.LastRun
	if last.Finished.IsZero() {
		fmt.Fprintln(c.err, "Last backup: never")
		return nil
	}
	ago := time.Since(last.Finished).Round(time.Minute)
	fmt.Fprintf(c.err, "Last backup: %s (%s ago)\n", last.Finished.Local().Format(time.DateTime), ago)
	printReport(c, last.Report)
	if last.Failures > 0 {
		fmt.Fprintf(c.err, "Failed runs in a row: %d\n", last.Failures)
	}
	return nil
}
