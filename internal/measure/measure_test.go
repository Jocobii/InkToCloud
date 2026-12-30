package measure

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

var start = time.Date(2026, 12, 30, 8, 0, 0, 0, time.UTC)

func sample(hours int, mode string, percent int, charging bool) Sample {
	return Sample{
		Time: start.Add(time.Duration(hours) * time.Hour), Mode: mode, Percent: percent, Charging: charging,
		CPU: 50 * time.Millisecond, Memory: 13 << 20, Uploaded: 1,
	}
}

func TestAppendAndRead(t *testing.T) {
	path := filepath.Join(t.TempDir(), "measurements.csv")
	want := []Sample{sample(0, ModeBaseline, 90, false), sample(1, ModeBackup, 88, true)}
	for _, s := range want {
		if err := Append(path, s); err != nil {
			t.Fatalf("Append() error = %v", err)
		}
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	got, err := Read(file)
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Read() = %+v, want %+v", got, want)
	}
}

func TestReadSkipsDamagedLines(t *testing.T) {
	const log = "2026-12-30T08:00:00Z,backup,90,false,50,1000,0\n2026-12-30T08:1\n" +
		"x,backup,90,false,50,1000,0\n2026-12-30T08:30:00Z,backup,89,false,50,1000,0\n"
	got, err := Read(strings.NewReader(log))
	if err != nil || len(got) != 2 {
		t.Errorf("Read() = %d samples, %v; want 2", len(got), err)
	}
}

func TestSummarize(t *testing.T) {
	got := Summarize([]Sample{
		sample(0, ModeBaseline, 90, false),
		sample(6, ModeBaseline, 89, false), // 1 point in 6 hours.
		sample(7, ModeBackup, 88, false),   // The mode changed: not counted.
		sample(13, ModeBackup, 86, false),  // 2 points in 6 hours.
		sample(14, ModeBackup, 87, true),   // Charging: not counted.
		sample(15, ModeBackup, 95, false),  // Was charging: not counted.
		sample(16, ModeBackup, 99, false),  // Charged in between: not counted.
	})

	baseline, backup := got[ModeBaseline], got[ModeBackup]
	if baseline.PerDay() != 4 || backup.PerDay() != 8 {
		t.Errorf("per day = %v and %v, want 4 and 8", baseline.PerDay(), backup.PerDay())
	}
	if backup.Samples != 5 || backup.Uploaded != 5 || backup.CPU != 250*time.Millisecond || backup.PeakMemory != 13<<20 {
		t.Errorf("backup summary = %+v", backup)
	}
	if (Summary{}).PerDay() != 0 {
		t.Error("an empty summary reports battery use")
	}
}
