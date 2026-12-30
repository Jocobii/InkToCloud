// Package measure records what automatic runs cost, to compare battery use with
// and without backups.
package measure

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"
)

// Modes tell apart the two halves of the comparison.
const (
	ModeBackup   = "backup"   // Backups run as usual.
	ModeBaseline = "baseline" // Only measurements are taken.
)

// Sample is one line of the log.
type Sample struct {
	Time     time.Time
	Mode     string
	Percent  int
	Charging bool
	CPU      time.Duration
	Memory   uint64 // Peak, in bytes.
	Uploaded int
}

// Append adds a sample to the file at path.
func Append(path string, s Sample) (err error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("save measurement: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()

	w := csv.NewWriter(file)
	w.Write([]string{
		s.Time.UTC().Format(time.RFC3339),
		s.Mode,
		strconv.Itoa(s.Percent),
		strconv.FormatBool(s.Charging),
		strconv.FormatInt(s.CPU.Milliseconds(), 10),
		strconv.FormatUint(s.Memory, 10),
		strconv.Itoa(s.Uploaded),
	})
	w.Flush()
	return w.Error()
}

// Read returns the samples in r. Damaged lines, for example after a power loss,
// are left out.
func Read(r io.Reader) ([]Sample, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = -1
	var samples []Sample
	for {
		fields, err := reader.Read()
		if errors.Is(err, io.EOF) {
			return samples, nil
		}
		var damaged *csv.ParseError
		if errors.As(err, &damaged) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("read measurements: %w", err)
		}
		if s, err := parse(fields); err == nil {
			samples = append(samples, s)
		}
	}
}

func parse(fields []string) (Sample, error) {
	if len(fields) != 7 {
		return Sample{}, errors.New("wrong number of fields")
	}
	when, err1 := time.Parse(time.RFC3339, fields[0])
	percent, err2 := strconv.Atoi(fields[2])
	charging, err3 := strconv.ParseBool(fields[3])
	cpu, err4 := strconv.ParseInt(fields[4], 10, 64)
	memory, err5 := strconv.ParseUint(fields[5], 10, 64)
	uploaded, err6 := strconv.Atoi(fields[6])
	return Sample{
		Time: when, Mode: fields[1], Percent: percent, Charging: charging,
		CPU: time.Duration(cpu) * time.Millisecond, Memory: memory, Uploaded: uploaded,
	}, errors.Join(err1, err2, err3, err4, err5, err6)
}

// Summary describes the samples of one mode.
type Summary struct {
	Samples    int
	OnBattery  time.Duration // Time covered by the battery figures.
	Drained    int           // Battery points lost in that time.
	CPU        time.Duration
	PeakMemory uint64
	Uploaded   int
}

// PerDay returns the battery points lost per day, or 0 without data.
func (s Summary) PerDay() float64 {
	if s.OnBattery <= 0 {
		return 0
	}
	return float64(s.Drained) / s.OnBattery.Hours() * 24
}

// Summarize groups samples by mode.
//
// Battery use is counted only between two neighboring samples of the same mode,
// if the tablet was not charging at either and the level did not rise.
func Summarize(samples []Sample) map[string]Summary {
	summaries := make(map[string]Summary)
	for i, s := range samples {
		sum := summaries[s.Mode]
		sum.Samples++
		sum.CPU += s.CPU
		sum.PeakMemory = max(sum.PeakMemory, s.Memory)
		sum.Uploaded += s.Uploaded
		if i > 0 {
			last := samples[i-1]
			elapsed := s.Time.Sub(last.Time)
			if last.Mode == s.Mode && !last.Charging && !s.Charging && s.Percent <= last.Percent && elapsed > 0 {
				sum.OnBattery += elapsed
				sum.Drained += last.Percent - s.Percent
			}
		}
		summaries[s.Mode] = sum
	}
	return summaries
}
