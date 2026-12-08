package msi761

import "sync"

// MockBackend simulates an MSI Mystic Light 761-byte controller in memory for demo mode and tests.
type MockBackend struct {
	mu           sync.Mutex
	info         DeviceInfo
	Applied      map[ZoneID]RGB
	ApplyCount   int
	RestoreCount int
	SetupReport  [SetupReportSize]byte
}

// NewMockBackend returns a pre-populated MockBackend representing MAG B860 TOMAHAWK WIFI (MS-7E39).
func NewMockBackend() *MockBackend {
	return &MockBackend{
		info: DeviceInfo{
			DevPath:     "/dev/hidraw0",
			HIDRaw:      "hidraw0",
			HIDID:       TargetHIDID,
			HIDName:     "MSI MYSTIC LIGHT",
			HIDUniq:     "7E3924101602",
			HIDPhys:     "usb-demo/input0",
			BoardVendor: "Micro-Star International Co., Ltd.",
			BoardName:   "MAG B860 TOMAHAWK WIFI (MS-7E39)",
			Writable:    true,
			PermString:  "-rw-rw----",
		},
		Applied:     make(map[ZoneID]RGB),
		SetupReport: BuildDirectSetupPacket(),
	}
}

func (m *MockBackend) Info() DeviceInfo { return m.info }
func (m *MockBackend) IsDemo() bool     { return true }

func (m *MockBackend) ReadSetup() ([SetupReportSize]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.SetupReport, nil
}

func (m *MockBackend) ApplyZones(colors map[ZoneID]RGB) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for k, v := range colors {
		m.Applied[k] = v
	}
	m.ApplyCount++
	return nil
}

func (m *MockBackend) RestoreSetup(raw []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	pkt, err := SanitizeRestorePacket(raw)
	if err != nil {
		return err
	}
	m.SetupReport = pkt
	m.RestoreCount++
	return nil
}

func (m *MockBackend) Close() error { return nil }
