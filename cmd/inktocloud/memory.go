package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// printPeakMemory writes the most physical memory this process has used, as
// Linux reports it. It writes nothing where that information is not available.
func printPeakMemory(c console) {
	f, err := os.Open("/proc/self/status")
	if err != nil {
		return
	}
	defer f.Close()

	lines := bufio.NewScanner(f)
	for lines.Scan() {
		if value, ok := strings.CutPrefix(lines.Text(), "VmHWM:"); ok {
			fmt.Fprintf(c.err, "Peak memory: %s\n", strings.TrimSpace(value))
			return
		}
	}
}
