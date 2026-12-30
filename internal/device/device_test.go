package device

import (
	"errors"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func text(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s + "\n")} }

func TestReadPower(t *testing.T) {
	tests := []struct {
		name  string
		files fstest.MapFS
		want  Power
	}{
		{"on battery", fstest.MapFS{
			"bat/type": text("Battery"), "bat/capacity": text("57"), "bat/status": text("Discharging"),
			"usb/type": text("USB"), "usb/online": text("0"),
		}, Power{Percent: 57}},
		{"charging", fstest.MapFS{
			"bat/type": text("Battery"), "bat/capacity": text("57"), "bat/status": text("Charging"),
		}, Power{Percent: 57, Charging: true}},
		{"plugged in, reported by the charger", fstest.MapFS{
			"bat/type": text("Battery"), "bat/capacity": text("80"), "bat/status": text("Not charging"),
			"usb/type": text("USB"), "usb/online": text("1"),
		}, Power{Percent: 80, Charging: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ReadPower(tt.files)
			if err != nil {
				t.Fatalf("ReadPower() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("ReadPower() = %+v, want %+v", got, tt.want)
			}
		})
	}

	for name, files := range map[string]fstest.MapFS{
		"no battery":       {"usb/type": text("USB")},
		"unreadable level": {"bat/type": text("Battery"), "bat/capacity": text("?")},
	} {
		if _, err := ReadPower(files); err == nil {
			t.Errorf("%s: ReadPower() succeeded", name)
		}
	}
}

func TestHasDefaultRoute(t *testing.T) {
	const header = "Iface\tDestination\tGateway\tFlags\tRefCnt\n"
	const usb = "usb1\t00630B0A\t00000000\t0001\t0\n"
	const wifi = "wlan0\t00000000\t0101A8C0\t0003\t0\n"
	if HasDefaultRoute(strings.NewReader(header + usb)) {
		t.Error("the USB cable counts as internet")
	}
	if !HasDefaultRoute(strings.NewReader(header + usb + wifi)) {
		t.Error("Wi-Fi was not recognized")
	}
}

func TestMemoryLimit(t *testing.T) {
	tests := []struct {
		name  string
		files fstest.MapFS
		want  uint64
	}{
		{"current kernels", fstest.MapFS{
			"proc/self/cgroup": text("0::/system.slice/x.service"),
			"sys/fs/cgroup/system.slice/x.service/memory.max": text("67108864"),
		}, 64 << 20},
		{"current kernels, no limit", fstest.MapFS{
			"proc/self/cgroup":           text("0::/x"),
			"sys/fs/cgroup/x/memory.max": text("max"),
		}, 0},
		{"older kernels", fstest.MapFS{
			"proc/self/cgroup": text("4:cpu,cpuacct:/x\n3:memory:/x"),
			"sys/fs/cgroup/memory/x/memory.limit_in_bytes": text("67108864"),
		}, 64 << 20},
		{"older kernels, no limit", fstest.MapFS{
			"proc/self/cgroup": text("3:memory:/x"),
			"sys/fs/cgroup/memory/x/memory.limit_in_bytes": text("9223372036854771712"),
		}, 0},
		{"memory control missing", fstest.MapFS{"proc/self/cgroup": text("0::/x")}, 0},
	}
	for _, tt := range tests {
		got, err := MemoryLimit(tt.files)
		if err != nil || got != tt.want {
			t.Errorf("%s: MemoryLimit() = %d, %v; want %d", tt.name, got, err, tt.want)
		}
	}
}

func TestLock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lock")
	first, err := Lock(path)
	if err != nil {
		t.Fatalf("Lock() error = %v", err)
	}
	if _, err := Lock(path); !errors.Is(err, ErrLocked) {
		t.Errorf("second Lock() error = %v, want %v", err, ErrLocked)
	}
	first.Close()
	again, err := Lock(path)
	if err != nil {
		t.Fatalf("Lock() after release, error = %v", err)
	}
	again.Close()
}

func TestFreeSpace(t *testing.T) {
	dir := t.TempDir()
	if free, err := FreeSpace(dir); err != nil || free == 0 {
		t.Errorf("FreeSpace() = %d, %v", free, err)
	}
}

func TestIsReadOnlyNeedsProof(t *testing.T) {
	dir := t.TempDir()
	for _, path := range []string{dir, filepath.Join(dir, "missing")} {
		if IsReadOnly(path) {
			t.Errorf("IsReadOnly(%q) = true", path)
		}
	}
}

func TestHasStorageDevices(t *testing.T) {
	character := &fstest.MapFile{Mode: fs.ModeDevice | fs.ModeCharDevice}
	dev := fstest.MapFS{"null": character, "shm": {Mode: fs.ModeDir}}
	if exposed, err := HasStorageDevices(dev); err != nil || exposed {
		t.Errorf("HasStorageDevices() = %t, %v without disks", exposed, err)
	}
	dev["mmcblk0"] = &fstest.MapFile{Mode: fs.ModeDevice}
	if exposed, err := HasStorageDevices(dev); err != nil || !exposed {
		t.Errorf("HasStorageDevices() = %t, %v with a disk", exposed, err)
	}
}
