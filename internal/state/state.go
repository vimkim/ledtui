package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/vimkim/ledtui/internal/msi761"
)

const (
	stateFileName         = "state.json"
	factoryBackupFileName = "factory_0x50.bin"
)

// ZoneState stores the persistent configuration for a single ARGB header zone.
type ZoneState struct {
	Alias      string     `json:"alias,omitempty"`
	Enabled    bool       `json:"enabled"`
	Color      msi761.RGB `json:"color"`
	Brightness int        `json:"brightness"`
}

// Effective returns the RGB color to transmit to hardware.
func (z ZoneState) Effective() msi761.RGB {
	if !z.Enabled {
		return msi761.RGB{}
	}
	return z.Color.Scale(z.Brightness)
}

// AppState holds per-zone RGB configurations persisted in state.json.
type AppState struct {
	Zones map[msi761.ZoneID]ZoneState `json:"zones"`
}

// DefaultZoneState returns the default state for an unconfigured zone.
func DefaultZoneState() ZoneState {
	return ZoneState{
		Enabled:    false,
		Color:      msi761.RGB{R: 0x38, G: 0xBD, B: 0xF8},
		Brightness: 100,
	}
}

// DefaultState returns an AppState populated for all supported zones (all off by default).
func DefaultState() AppState {
	zones := make(map[msi761.ZoneID]ZoneState, len(msi761.AllZones()))
	for _, spec := range msi761.AllZones() {
		zones[spec.ID] = DefaultZoneState()
	}
	return AppState{Zones: zones}
}

// Normalize ensures all supported zones exist and brightness values stay within 0..100.
func (s *AppState) Normalize() {
	if s.Zones == nil {
		s.Zones = make(map[msi761.ZoneID]ZoneState)
	}
	for _, spec := range msi761.AllZones() {
		zs, ok := s.Zones[spec.ID]
		if !ok {
			zs = DefaultZoneState()
		}
		zs.Alias = strings.TrimSpace(zs.Alias)
		if zs.Brightness < 0 {
			zs.Brightness = 0
		}
		if zs.Brightness > 100 {
			zs.Brightness = 100
		}
		s.Zones[spec.ID] = zs
	}
}

// SetAlias assigns or clears a human-friendly alias for a zone.
func (s *AppState) SetAlias(id msi761.ZoneID, rawAlias string) error {
	s.Normalize()
	if _, ok := msi761.ZoneSpecByID(id); !ok {
		return fmt.Errorf("unknown zone %q", id)
	}
	alias := strings.TrimSpace(rawAlias)
	if alias == "" {
		zs := s.Zones[id]
		zs.Alias = ""
		s.Zones[id] = zs
		return nil
	}
	if strings.Contains(alias, ",") {
		return errors.New("alias cannot contain commas")
	}
	if utf8.RuneCountInString(alias) > 24 {
		return errors.New("alias must be 24 characters or fewer")
	}
	for _, other := range msi761.AllZones() {
		if other.ID == id {
			continue
		}
		otherAlias := s.Zones[other.ID].Alias
		if strings.EqualFold(alias, string(other.ID)) ||
			strings.EqualFold(alias, other.Label) ||
			(otherAlias != "" && strings.EqualFold(alias, otherAlias)) {
			return fmt.Errorf("alias %q conflicts with zone %s", alias, other.Label)
		}
	}
	zs := s.Zones[id]
	zs.Alias = alias
	s.Zones[id] = zs
	return nil
}

// ResolveZoneToken resolves a zone ID, hardware label, or configured alias (case-insensitive).
func (s AppState) ResolveZoneToken(token string) (msi761.ZoneID, bool) {
	norm := strings.TrimSpace(token)
	if norm == "" {
		return "", false
	}
	for _, spec := range msi761.AllZones() {
		if strings.EqualFold(norm, string(spec.ID)) || strings.EqualFold(norm, spec.Label) {
			return spec.ID, true
		}
		if alias := strings.TrimSpace(s.Zones[spec.ID].Alias); alias != "" && strings.EqualFold(norm, alias) {
			return spec.ID, true
		}
	}
	return "", false
}

// DisplayName returns the zone's configured alias if present, otherwise its hardware label.
func (s AppState) DisplayName(spec msi761.ZoneSpec) string {
	if zs, ok := s.Zones[spec.ID]; ok {
		if alias := strings.TrimSpace(zs.Alias); alias != "" {
			return alias
		}
	}
	return spec.Label
}

// EffectiveColors computes the effective RGB values to send for every zone.
func (s AppState) EffectiveColors() map[msi761.ZoneID]msi761.RGB {
	out := make(map[msi761.ZoneID]msi761.RGB, len(msi761.AllZones()))
	for _, spec := range msi761.AllZones() {
		zs, ok := s.Zones[spec.ID]
		if !ok {
			zs = DefaultZoneState()
		}
		out[spec.ID] = zs.Effective()
	}
	return out
}

// ConfigDir returns the ledtui configuration directory, respecting XDG_CONFIG_HOME and SUDO_USER.
func ConfigDir() (string, error) {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "ledtui"), nil
	}
	if sudoUser := os.Getenv("SUDO_USER"); sudoUser != "" && os.Getenv("HOME") == "/root" {
		if u, err := user.Lookup(sudoUser); err == nil && u.HomeDir != "" {
			return filepath.Join(u.HomeDir, ".config", "ledtui"), nil
		}
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "ledtui"), nil
}

// StatePath returns the full path to state.json inside dir.
func StatePath(dir string) string {
	return filepath.Join(dir, stateFileName)
}

// Load reads state.json from dir, returning DefaultState() if the file does not exist yet.
func Load(dir string) (AppState, error) {
	p := StatePath(dir)
	data, err := os.ReadFile(p)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return DefaultState(), nil
		}
		return DefaultState(), fmt.Errorf("read %s: %w", p, err)
	}
	var st AppState
	if err := json.Unmarshal(data, &st); err != nil {
		return DefaultState(), fmt.Errorf("parse %s: %w", p, err)
	}
	st.Normalize()
	return st, nil
}

// Save atomically writes state.json inside dir using a temporary file and rename.
func Save(dir string, st AppState) error {
	st.Normalize()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("mkdir %s: %w", dir, err)
	}
	chownToSudoUserIfRoot(dir)
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	tmp, err := os.CreateTemp(dir, "state-*.json.tmp")
	if err != nil {
		return fmt.Errorf("create temp state: %w", err)
	}
	tmpPath := tmp.Name()
	cleanup := func() { _ = os.Remove(tmpPath) }

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Chmod(0o644); err != nil {
		_ = tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return err
	}
	chownToSudoUserIfRoot(tmpPath)
	if err := os.Rename(tmpPath, StatePath(dir)); err != nil {
		cleanup()
		return err
	}
	return nil
}

// FactoryBackupPath returns the full path to factory_0x50.bin inside dir.
func FactoryBackupPath(dir string) string {
	return filepath.Join(dir, factoryBackupFileName)
}

// EnsureFactoryBackup writes raw (290-byte 0x50 report) to factory_0x50.bin only if not already present.
// Returns (true, nil) when a new backup was written, or (false, nil) if one already existed.
func EnsureFactoryBackup(dir string, raw []byte) (bool, error) {
	pkt, err := msi761.SanitizeRestorePacket(raw)
	if err != nil {
		return false, err
	}
	p := FactoryBackupPath(dir)
	if _, err := os.Stat(p); err == nil {
		return false, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return false, err
	}
	chownToSudoUserIfRoot(dir)
	if err := os.WriteFile(p, pkt[:], 0o644); err != nil {
		return false, err
	}
	chownToSudoUserIfRoot(p)
	return true, nil
}

func chownToSudoUserIfRoot(path string) {
	if os.Geteuid() != 0 {
		return
	}
	uidStr := os.Getenv("SUDO_UID")
	gidStr := os.Getenv("SUDO_GID")
	if uidStr == "" || gidStr == "" {
		return
	}
	uid, uerr := strconv.Atoi(uidStr)
	gid, gerr := strconv.Atoi(gidStr)
	if uerr != nil || gerr != nil || uid <= 0 || gid <= 0 {
		return
	}
	_ = os.Chown(path, uid, gid)
}

// LoadFactoryBackup reads and validates factory_0x50.bin from dir.
func LoadFactoryBackup(dir string) ([msi761.SetupReportSize]byte, error) {
	raw, err := os.ReadFile(FactoryBackupPath(dir))
	if err != nil {
		return [msi761.SetupReportSize]byte{}, err
	}
	return msi761.SanitizeRestorePacket(raw)
}
