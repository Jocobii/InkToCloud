package backup

import "time"

// State is what the runner remembers between runs.
type State struct {
	Documents map[DocumentID]Record `json:"documents"`
	LastRun   LastRun               `json:"lastRun"`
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
}

// LastRun describes the most recent run.
type LastRun struct {
	Finished time.Time `json:"finished"`
	Report   Report    `json:"report"`
	// Failures counts the failed runs in a row.
	Failures int `json:"failures"`
}

// Wait returns how long automatic runs should pause after this one ended. It
// grows while runs keep failing, so that a lasting problem does not use up the
// battery.
func (l LastRun) Wait() time.Duration {
	const (
		tolerated = 3
		longest   = 6 * time.Hour
	)
	if l.Failures < tolerated {
		return 0
	}
	wait := 30 * time.Minute
	for range l.Failures - tolerated {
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
	Failed    int   `json:"failed"`
	Missing   int   `json:"missing"` // Disappeared at once; needs confirmation.
	Bytes     int64 `json:"bytes"`
}
