//go:build linux

package msi761

import (
	"errors"
	"fmt"
	"os"
	"sync"
	"syscall"
	"unsafe"
)

// ErrPermissionDenied indicates the hidraw device exists but lacks read/write permissions.
var ErrPermissionDenied = errors.New("permission denied opening hidraw device")

// Backend defines hardware or simulated RGB control operations.
type Backend interface {
	Info() DeviceInfo
	IsDemo() bool
	ReadSetup() ([SetupReportSize]byte, error)
	ApplyZones(colors map[ZoneID]RGB) error
	RestoreSetup(raw []byte) error
	Close() error
}

func hidiocsfeature(length uintptr) uintptr {
	return (3 << 30) | (length << 16) | (uintptr('H') << 8) | 0x06
}

func hidiocgfeature(length uintptr) uintptr {
	return (3 << 30) | (length << 16) | (uintptr('H') << 8) | 0x07
}

// HIDBackend communicates directly with /dev/hidrawN via Linux HIDIOCSFEATURE/HIDIOCGFEATURE ioctls.
type HIDBackend struct {
	mu          sync.Mutex
	info        DeviceInfo
	file        *os.File
	initialized bool
}

// OpenHIDBackend opens a verified 0db0:0076 hidraw device for read/write control.
func OpenHIDBackend(info DeviceInfo) (*HIDBackend, error) {
	f, err := os.OpenFile(info.DevPath, os.O_RDWR, 0)
	if err != nil {
		if errors.Is(err, os.ErrPermission) || errors.Is(err, syscall.EACCES) {
			return nil, fmt.Errorf("%w: %s", ErrPermissionDenied, info.DevPath)
		}
		return nil, fmt.Errorf("open %s: %w", info.DevPath, err)
	}
	info.Writable = true
	return &HIDBackend{info: info, file: f}, nil
}

func (b *HIDBackend) Info() DeviceInfo {
	return b.info
}

func (b *HIDBackend) IsDemo() bool {
	return false
}

func (b *HIDBackend) ReadSetup() ([SetupReportSize]byte, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.readSetupLocked()
}

func (b *HIDBackend) readSetupLocked() ([SetupReportSize]byte, error) {
	var buf [SetupReportSize]byte
	if b.file == nil {
		return buf, errors.New("hidraw device is closed")
	}
	buf[0] = SetupReportID
	if err := b.ioctlFeature(hidiocgfeature(SetupReportSize), buf[:]); err != nil {
		return buf, fmt.Errorf("get feature 0x50: %w", err)
	}
	return buf, nil
}

func (b *HIDBackend) ensureHandshakeLocked() error {
	if b.initialized {
		return nil
	}
	if _, err := b.readSetupLocked(); err != nil {
		return err
	}
	var dummy [PerLEDReportSize]byte
	dummy[0] = PerLEDReportID
	if err := b.ioctlFeature(hidiocgfeature(PerLEDReportSize), dummy[:]); err != nil {
		return fmt.Errorf("get feature 0x51: %w", err)
	}
	setup := BuildDirectSetupPacket()
	if err := b.ioctlFeature(hidiocsfeature(SetupReportSize), setup[:]); err != nil {
		return fmt.Errorf("send 0x50 direct setup: %w", err)
	}
	b.initialized = true
	return nil
}

func (b *HIDBackend) ApplyZones(colors map[ZoneID]RGB) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.file == nil {
		return errors.New("hidraw device is closed")
	}
	if err := b.ensureHandshakeLocked(); err != nil {
		return err
	}
	for _, spec := range AllZones() {
		c, ok := colors[spec.ID]
		if !ok {
			continue
		}
		pkt := BuildPerLEDPacket(spec.Hdr0, spec.Hdr1, c)
		if err := b.ioctlFeature(hidiocsfeature(PerLEDReportSize), pkt[:]); err != nil {
			return fmt.Errorf("apply zone %s: %w", spec.Label, err)
		}
	}
	return nil
}

func (b *HIDBackend) RestoreSetup(raw []byte) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.file == nil {
		return errors.New("hidraw device is closed")
	}
	pkt, err := SanitizeRestorePacket(raw)
	if err != nil {
		return err
	}
	if err := b.ioctlFeature(hidiocsfeature(SetupReportSize), pkt[:]); err != nil {
		return fmt.Errorf("restore 0x50 setup: %w", err)
	}
	b.initialized = false
	return nil
}

func (b *HIDBackend) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.file == nil {
		return nil
	}
	err := b.file.Close()
	b.file = nil
	return err
}

func (b *HIDBackend) ioctlFeature(req uintptr, buf []byte) error {
	_, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		b.file.Fd(),
		req,
		uintptr(unsafe.Pointer(&buf[0])),
	)
	if errno != 0 {
		return errno
	}
	return nil
}

// ReadOnlyBackend lets the TUI launch safely and show permission guidance when hidraw lacks write access.
type ReadOnlyBackend struct {
	info DeviceInfo
}

// NewReadOnlyBackend wraps a discovered DeviceInfo without opening the device node.
func NewReadOnlyBackend(info DeviceInfo) *ReadOnlyBackend {
	return &ReadOnlyBackend{info: info}
}

func (r *ReadOnlyBackend) Info() DeviceInfo { return r.info }
func (r *ReadOnlyBackend) IsDemo() bool     { return false }
func (r *ReadOnlyBackend) ReadSetup() ([SetupReportSize]byte, error) {
	return [SetupReportSize]byte{}, fmt.Errorf("%w: %s", ErrPermissionDenied, r.info.DevPath)
}
func (r *ReadOnlyBackend) ApplyZones(map[ZoneID]RGB) error {
	return fmt.Errorf("%w: %s", ErrPermissionDenied, r.info.DevPath)
}
func (r *ReadOnlyBackend) RestoreSetup([]byte) error {
	return fmt.Errorf("%w: %s", ErrPermissionDenied, r.info.DevPath)
}
func (r *ReadOnlyBackend) Close() error { return nil }
