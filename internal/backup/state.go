package backup

import "time"

// State is what the runner remembers between runs.
type State struct {
	Documents map[DocumentID]Record `json:"documents"`
	LastRun   LastRun               `json:"lastRun"`

	// Troubles holds the documents whose last attempt failed.
	Troubles map[DocumentID]Trouble `json:"troubles,omitempty"`
}

// Trouble describes a document that could not be backed up. It is tried after
// the others and less and less often, so it does not hold them back.
type Trouble struct {
	// Failures counts the failed attempts in a row.
	Failures int       `json:"failures"`
	Last     time.Time `json:"last"`
}

// waiting reports whether it is too early for another automatic attempt.
func (t Trouble) waiting(now time.Time) bool {
	elapsed := now.Sub(t.Last)
	// A negative time means that the clock was corrected.
	return elapsed >= 0 && elapsed < waitAfter(t.Failures)
}

// Record describes the version of a document that the destination confirmed.
type Record struct {
	Name        string   `json:"name"`
	Path        []string `json:"path"`
	Fingerprint string   `json:"fingerprint"`
	SHA256      string   `json:"sha256,omitempty"`

	// Retired means the document left the tablet and its backup was set aside.
	Retired bool `json:"retired,omitempty"`

	// TooLarge means this version was refused for its size. It is not tried
	// again until it changes.
	TooLarge bool `json:"tooLarge,omitempty"`

	// Refused means the destination did not accept this version. It is not
	// tried again until it changes.
	Refused bool `json:"refused,omitempty"`
}

// LastRun describes the most recent run.
type LastRun struct {
	Finished time.Time `json:"finished"`
	Report   Report    `json:"report"`
	// Failures counts the runs in a row that could not be completed. A problem
	// with a single document does not count.
	Failures int `json:"failures"`
}

// Wait returns how long automatic runs should pause after this one ended.
func (l LastRun) Wait() time.Duration {
	return waitAfter(l.Failures)
}

// waitAfter returns how long to pause after some failures in a row. It grows, so
// that a lasting problem does not use up the battery.
func waitAfter(failures int) time.Duration {
	const (
		tolerated = 3
		longest   = 6 * time.Hour
	)
	if failures < tolerated {
		return 0
	}
	wait := 30 * time.Minute
	for range failures - tolerated {
		if wait *= 2; wait >= longest {
			return longest
		}
	}
	return wait
}

// Report counts what a run did.
type Report struct {
	Uploaded  int   `json:"uploaded"`
	Moved     int   `json:"moved"`
	Retired   int   `json:"retired"`
	Unchanged int   `json:"unchanged"`
	Postponed int   `json:"postponed"` // Being edited, or waiting for the charger.
	TooLarge  int   `json:"tooLarge"`
	Refused   int   `json:"refused"`
	Failed    int   `json:"failed"`
	Missing   int   `json:"missing"` // Disappeared at once; needs confirmation.
	Bytes     int64 `json:"bytes"`
}
