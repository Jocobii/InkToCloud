package backup

import (
	"testing"
	"time"
)

func TestLastRunWait(t *testing.T) {
	tests := map[int]time.Duration{
		0: 0, 2: 0, 3: 30 * time.Minute, 4: time.Hour, 6: 4 * time.Hour, 7: 6 * time.Hour, 1000: 6 * time.Hour,
	}
	for failures, want := range tests {
		if got := (LastRun{Failures: failures}).Wait(); got != want {
			t.Errorf("Wait() after %d failures = %v, want %v", failures, got, want)
		}
	}
}
