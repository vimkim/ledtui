package msi761

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// DeviceInfo holds sysfs/DMI metadata and permission state for a discovered hidraw controller.
type DeviceInfo struct {
	DevPath     string
	HIDRaw      string
	HIDID       string
	HIDName     string
	HIDUniq     string
	HIDPhys     string
	BoardVendor string
	BoardName   string
	Writable    bool
	PermString  string
}

// DisplayBoard returns a concise motherboard name for display.
func (d DeviceInfo) DisplayBoard() string {
	if d.BoardName != "" {
		return d.BoardName
	}
	if d.HIDName != "" {
		return d.HIDName
	}
	return "MSI MYSTIC LIGHT"
}

// Discover scans sysfs hidraw entries for MSI Mystic Light 0db0:0076 devices.
func Discover() ([]DeviceInfo, error) {
	matches, err := filepath.Glob("/sys/class/hidraw/hidraw*/device/uevent")
	if err != nil {
		return nil, err
	}
	sort.Strings(matches)

	vendor, board := readDMIBoard()
	var devices []DeviceInfo
	for _, ueventPath := range matches {
		kv, err := parseUevent(ueventPath)
		if err != nil {
			continue
		}
		if !strings.EqualFold(kv["HID_ID"], TargetHIDID) {
			continue
		}
		hidrawName := filepath.Base(filepath.Dir(filepath.Dir(ueventPath)))
		devPath := filepath.Join("/dev", hidrawName)
		writable, perm := probeDeviceAccess(devPath)
		devices = append(devices, DeviceInfo{
			DevPath:     devPath,
			HIDRaw:      hidrawName,
			HIDID:       kv["HID_ID"],
			HIDName:     kv["HID_NAME"],
			HIDUniq:     kv["HID_UNIQ"],
			HIDPhys:     kv["HID_PHYS"],
			BoardVendor: vendor,
			BoardName:   board,
			Writable:    writable,
			PermString:  perm,
		})
	}
	return devices, nil
}

// Resolve selects and validates a target 0db0:0076 hidraw device.
func Resolve(explicitPath string) (DeviceInfo, error) {
	devices, err := Discover()
	if err != nil {
		return DeviceInfo{}, err
	}
	if explicitPath != "" {
		for _, dev := range devices {
			if dev.DevPath == explicitPath {
				return dev, nil
			}
		}
		return DeviceInfo{}, fmt.Errorf("refusing %s: not a verified MSI Mystic Light (0db0:0076) hidraw device", explicitPath)
	}
	if len(devices) == 0 {
		return DeviceInfo{}, fmt.Errorf("no MSI Mystic Light (0db0:0076) hidraw device found")
	}
	return devices[0], nil
}

func parseUevent(path string) (map[string]string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	out := make(map[string]string)
	for _, line := range strings.Split(string(raw), "\n") {
		if k, v, ok := strings.Cut(line, "="); ok {
			out[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return out, nil
}

func readDMIBoard() (vendor, board string) {
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join("/sys/class/dmi/id", name))
		if err != nil {
			return ""
		}
		return strings.TrimSpace(string(b))
	}
	return read("board_vendor"), read("board_name")
}

func probeDeviceAccess(devPath string) (bool, string) {
	st, err := os.Stat(devPath)
	if err != nil {
		return false, fmt.Sprintf("unavailable (%v)", err)
	}
	perm := st.Mode().Perm().String()
	f, err := os.OpenFile(devPath, os.O_RDWR, 0)
	if err != nil {
		return false, perm
	}
	_ = f.Close()
	return true, perm
}
