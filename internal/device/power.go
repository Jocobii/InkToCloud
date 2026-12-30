// Package device reads the condition of the tablet: power, network, storage and
// the limits that the system applies to this program.
package device

import (
	"errors"
	"fmt"
	"io/fs"
	"strconv"
	"strings"
)

// PowerDir is where Linux describes batteries and chargers.
const PowerDir = "/sys/class/power_supply"

// Power is the state of the battery.
type Power struct {
	Percent  int
	Charging bool // Also true when full and still plugged in.
}

// ReadPower finds the battery among the power supplies in files.
func ReadPower(files fs.FS) (Power, error) {
	supplies, err := fs.ReadDir(files, ".")
	if err != nil {
		return Power{}, fmt.Errorf("read power supplies: %w", err)
	}

	var power Power
	found := false
	for _, supply := range supplies {
		read := func(name string) string {
			data, err := fs.ReadFile(files, supply.Name()+"/"+name)
			if err != nil {
				return ""
			}
			return strings.TrimSpace(string(data))
		}
		if read("type") != "Battery" {
			power.Charging = power.Charging || read("online") == "1"
			continue
		}
		percent, err := strconv.Atoi(read("capacity"))
		if err != nil || percent < 0 || percent > 100 {
			continue
		}
		status := read("status")
		power.Percent, found = percent, true
		power.Charging = power.Charging || status == "Charging" || status == "Full"
	}
	if !found {
		return Power{}, errors.New("read power supplies: no battery found")
	}
	return power, nil
}
