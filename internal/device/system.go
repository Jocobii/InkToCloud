package device

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
	"syscall"
)

// RouteFile lists the network routes on Linux.
const RouteFile = "/proc/net/route"

// ErrLocked means another copy of the program is working.
var ErrLocked = errors.New("another backup is running")

// HasDefaultRoute reports whether routes, in the format of RouteFile, include a
// way to the internet. The USB cable alone does not add one.
func HasDefaultRoute(routes io.Reader) bool {
	const up = 1
	lines := bufio.NewScanner(routes)
	for lines.Scan() {
		fields := strings.Fields(lines.Text())
		if len(fields) < 4 || fields[1] != "00000000" {
			continue
		}
		if flags, err := strconv.ParseUint(fields[3], 16, 16); err == nil && flags&up != 0 {
			return true
		}
	}
	return false
}

// FreeSpace returns the bytes available in the file system that holds dir.
func FreeSpace(dir string) (uint64, error) {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(dir, &stat); err != nil {
		return 0, fmt.Errorf("measure free space: %w", err)
	}
	return uint64(stat.Bavail) * uint64(stat.Bsize), nil
}

// Lock takes an exclusive lock on the file at path, or returns ErrLocked. The
// system releases it if the program ends unexpectedly.
func Lock(path string) (io.Closer, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("lock: %w", err)
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		file.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, ErrLocked
		}
		return nil, fmt.Errorf("lock: %w", err)
	}
	return file, nil
}

// IsReadOnly reports whether the system mounts dir read-only for this program.
// Any other reason for not being able to write there proves nothing.
func IsReadOnly(dir string) bool {
	const writeAccess = 2
	return errors.Is(syscall.Access(dir, writeAccess), syscall.EROFS)
}

// HasStorageDevices reports whether this program can see disks in dev, the
// folder with the system's devices. Writing to one could damage the tablet.
func HasStorageDevices(dev fs.FS) (bool, error) {
	entries, err := fs.ReadDir(dev, ".")
	if err != nil {
		return false, fmt.Errorf("look for storage devices: %w", err)
	}
	return slices.ContainsFunc(entries, func(entry fs.DirEntry) bool {
		return entry.Type()&fs.ModeDevice != 0 && entry.Type()&fs.ModeCharDevice == 0
	}), nil
}

// MemoryLimit returns the most memory the system lets this program use. It
// returns 0 if there is no limit. root is the file system from "/".
func MemoryLimit(root fs.FS) (uint64, error) {
	groups, err := fs.ReadFile(root, "proc/self/cgroup")
	if err != nil {
		return 0, fmt.Errorf("find memory limit: %w", err)
	}
	for line := range strings.Lines(string(groups)) {
		// Each line is "number:controllers:path".
		fields := strings.SplitN(strings.TrimSpace(line), ":", 3)
		if len(fields) != 3 {
			continue
		}
		var file string
		switch controllers := strings.Split(fields[1], ","); {
		case fields[1] == "":
			file = path.Join("sys/fs/cgroup", fields[2], "memory.max")
		case controllers[0] == "memory":
			file = path.Join("sys/fs/cgroup/memory", fields[2], "memory.limit_in_bytes")
		default:
			continue
		}
		data, err := fs.ReadFile(root, file)
		if err != nil {
			continue
		}
		limit, err := strconv.ParseUint(strings.TrimSpace(string(data)), 10, 64)
		// Older kernels write a huge number instead of "max".
		if err == nil && limit < 1<<50 {
			return limit, nil
		}
	}
	return 0, nil
}

// PeakMemory returns the most physical memory this program has used, in bytes,
// or 0 where the system does not report it.
func PeakMemory() uint64 {
	file, err := os.Open("/proc/self/status")
	if err != nil {
		return 0
	}
	defer file.Close()

	lines := bufio.NewScanner(file)
	for lines.Scan() {
		if value, ok := strings.CutPrefix(lines.Text(), "VmHWM:"); ok {
			kilobytes, err := strconv.ParseUint(strings.TrimSuffix(strings.TrimSpace(value), " kB"), 10, 64)
			if err != nil {
				return 0
			}
			return kilobytes << 10
		}
	}
	return 0
}
