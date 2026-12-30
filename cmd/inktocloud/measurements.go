package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"syscall"
	"time"

	"github.com/Jocobii/InkToCloud/internal/device"
	"github.com/Jocobii/InkToCloud/internal/measure"
)

// takeMeasurement records battery use without a backup, for comparison.
func takeMeasurement(_ context.Context, args []string, c console) error {
	flags := flag.NewFlagSet("measure", flag.ContinueOnError)
	where := addPlaces(flags)
	if err := parseFlags(flags, args, c); err != nil {
		return err
	}
	power, err := device.ReadPower(os.DirFS(device.PowerDir))
	if err != nil {
		return err
	}
	return saveMeasurement(where, measure.ModeBaseline, power, 0)
}

func saveMeasurement(where *places, mode string, power device.Power, uploaded int) error {
	return measure.Append(where.measurements(), measure.Sample{
		Time:     time.Now(),
		Mode:     mode,
		Percent:  power.Percent,
		Charging: power.Charging,
		CPU:      processorTime(),
		Memory:   device.PeakMemory(),
		Uploaded: uploaded,
	})
}

// processorTime returns how long this program has kept the processor busy.
func processorTime() time.Duration {
	var usage syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &usage); err != nil {
		return 0
	}
	return time.Duration(usage.Utime.Nano() + usage.Stime.Nano())
}

func showMeasurements(_ context.Context, args []string, c console) error {
	flags := flag.NewFlagSet("measurements", flag.ContinueOnError)
	where := addPlaces(flags)
	if err := parseFlags(flags, args, c); err != nil {
		return err
	}
	file, err := os.Open(where.measurements())
	if errors.Is(err, fs.ErrNotExist) {
		return errors.New("there are no measurements yet; use inktocloud schedule --until-restart --measure")
	}
	if err != nil {
		return fmt.Errorf("read measurements: %w", err)
	}
	defer file.Close()
	samples, err := measure.Read(file)
	if err != nil {
		return err
	}

	summaries := measure.Summarize(samples)
	for _, mode := range []string{measure.ModeBaseline, measure.ModeBackup} {
		s := summaries[mode]
		fmt.Fprintf(c.out, "%s: %d samples, %.1f hours on battery\n", mode, s.Samples, s.OnBattery.Hours())
		if s.Samples == 0 {
			continue
		}
		fmt.Fprintf(c.out, "  Battery: %d points, %.1f per day\n", s.Drained, s.PerDay())
		fmt.Fprintf(c.out, "  Processor: %.2f s per run\n", s.CPU.Seconds()/float64(s.Samples))
		fmt.Fprintf(c.out, "  Peak memory: %s\n", formatBytes(int64(s.PeakMemory)))
		fmt.Fprintf(c.out, "  Documents uploaded: %d\n", s.Uploaded)
	}
	return nil
}
