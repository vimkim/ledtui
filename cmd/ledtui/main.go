package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/vimkim/ledtui/internal/msi761"
	"github.com/vimkim/ledtui/internal/state"
	"github.com/vimkim/ledtui/internal/tui"
)

const version = "0.1.0"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	global := flag.NewFlagSet("ledtui", flag.ContinueOnError)
	deviceFlag := global.String("device", "", "Explicit /dev/hidrawN path (must match 0db0:0076)")
	demoFlag := global.Bool("demo", false, "Run with simulated MSI Mystic Light backend")
	versionFlag := global.Bool("version", false, "Print version and exit")
	global.Usage = printUsage

	if err := global.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if *versionFlag {
		fmt.Printf("ledtui %s\n", version)
		return nil
	}

	rest := global.Args()
	if len(rest) == 0 {
		return runTUI(*deviceFlag, *demoFlag)
	}

	sub := rest[0]
	subArgs := rest[1:]
	switch sub {
	case "tui":
		return runTUI(*deviceFlag, *demoFlag)
	case "off":
		return cmdOff(*deviceFlag, *demoFlag, subArgs)
	case "color":
		return cmdColor(*deviceFlag, *demoFlag, subArgs)
	case "apply":
		return cmdApply(*deviceFlag, *demoFlag)
	case "restore":
		return cmdRestore(*deviceFlag, *demoFlag, subArgs)
	case "status":
		return cmdStatus(*deviceFlag, *demoFlag)
	case "rename":
		return cmdRename(subArgs)
	case "udev-rule":
		printUdevRule()
		return nil
	case "systemd-unit":
		printSystemdUnit()
		return nil
	case "help", "-h", "--help":
		printUsage()
		return nil
	default:
		return fmt.Errorf("unknown subcommand %q (run 'ledtui help' for usage)", sub)
	}
}

func openBackend(devicePath string, demo bool, allowReadOnly bool) (msi761.Backend, bool, error) {
	if demo {
		return msi761.NewMockBackend(), false, nil
	}
	info, err := msi761.Resolve(devicePath)
	if err != nil {
		return nil, false, err
	}
	b, err := msi761.OpenHIDBackend(info)
	if err != nil {
		if allowReadOnly && errors.Is(err, msi761.ErrPermissionDenied) {
			return msi761.NewReadOnlyBackend(info), true, nil
		}
		return nil, false, err
	}
	return b, false, nil
}

func ensureFactoryBackupIfMissing(cfgDir string, backend msi761.Backend) {
	if cfgDir == "" || backend == nil || backend.IsDemo() {
		return
	}
	if _, err := os.Stat(state.FactoryBackupPath(cfgDir)); err == nil {
		return
	}
	if raw, err := backend.ReadSetup(); err == nil {
		_, _ = state.EnsureFactoryBackup(cfgDir, raw[:])
	}
}

func runTUI(devicePath string, demo bool) error {
	cfgDir, err := state.ConfigDir()
	if err != nil {
		return err
	}
	st, err := state.Load(cfgDir)
	if err != nil {
		st = state.DefaultState()
	}

	backend, readOnly, err := openBackend(devicePath, demo, true)
	if err != nil {
		return err
	}
	defer func() { _ = backend.Close() }()

	if !readOnly {
		ensureFactoryBackupIfMissing(cfgDir, backend)
	}

	permHint := ""
	if readOnly {
		permHint = fmt.Sprintf("Permission denied on %s — run 'ledtui udev-rule' for rootless access, or 'sudo ledtui'", backend.Info().DevPath)
	}

	model := tui.NewModel(tui.Options{
		Backend:   backend,
		ConfigDir: cfgDir,
		State:     st,
		ReadOnly:  readOnly,
		PermHint:  permHint,
	})
	prog := tea.NewProgram(model, tea.WithAltScreen())
	_, err = prog.Run()
	return err
}

func cmdOff(devicePath string, demo bool, args []string) error {
	fs := flag.NewFlagSet("off", flag.ContinueOnError)
	var zones multiZoneFlag
	fs.Var(&zones, "zone", "Target zone(s) or alias: jargb1,jargb2,jargb3,jaf (default: all)")
	if err := fs.Parse(args); err != nil {
		return err
	}

	cfgDir, err := state.ConfigDir()
	if err != nil {
		return err
	}
	st, err := state.Load(cfgDir)
	if err != nil {
		st = state.DefaultState()
	}
	targetIDs, err := resolveZoneSelection(st, zones)
	if err != nil {
		return err
	}
	for _, id := range targetIDs {
		zs := st.Zones[id]
		zs.Enabled = false
		st.Zones[id] = zs
	}

	backend, _, err := openBackend(devicePath, demo, false)
	if err != nil {
		return err
	}
	defer func() { _ = backend.Close() }()

	ensureFactoryBackupIfMissing(cfgDir, backend)
	if err := backend.ApplyZones(st.EffectiveColors()); err != nil {
		return err
	}
	if err := state.Save(cfgDir, st); err != nil {
		return err
	}
	fmt.Printf("Turned OFF %s on %s\n", formatZoneIDs(targetIDs), backend.Info().DevPath)
	return nil
}

func cmdColor(devicePath string, demo bool, args []string) error {
	fs := flag.NewFlagSet("color", flag.ContinueOnError)
	brightness := fs.Int("brightness", 100, "Brightness percentage (0-100)")
	var zones multiZoneFlag
	fs.Var(&zones, "zone", "Target zone(s) or alias: jargb1,jargb2,jargb3,jaf (default: all)")

	// Allow positional RRGGBB before or after flags.
	reordered, positional := splitFlagsAndPositional(args, map[string]bool{"--brightness": true, "-brightness": true, "--zone": true, "-zone": true})
	if err := fs.Parse(reordered); err != nil {
		return err
	}
	positional = append(positional, fs.Args()...)
	if len(positional) != 1 {
		return errors.New("usage: ledtui color <RRGGBB> [--brightness 0-100] [--zone jaf,jargb1,...]")
	}
	rgb, err := msi761.ParseHex(positional[0])
	if err != nil {
		return err
	}
	if *brightness < 0 || *brightness > 100 {
		return fmt.Errorf("brightness must be 0..100, got %d", *brightness)
	}

	cfgDir, err := state.ConfigDir()
	if err != nil {
		return err
	}
	st, err := state.Load(cfgDir)
	if err != nil {
		st = state.DefaultState()
	}
	targetIDs, err := resolveZoneSelection(st, zones)
	if err != nil {
		return err
	}
	for _, id := range targetIDs {
		zs := st.Zones[id]
		zs.Enabled = true
		zs.Color = rgb
		zs.Brightness = *brightness
		st.Zones[id] = zs
	}

	backend, _, err := openBackend(devicePath, demo, false)
	if err != nil {
		return err
	}
	defer func() { _ = backend.Close() }()

	ensureFactoryBackupIfMissing(cfgDir, backend)
	if err := backend.ApplyZones(st.EffectiveColors()); err != nil {
		return err
	}
	if err := state.Save(cfgDir, st); err != nil {
		return err
	}
	fmt.Printf("Applied %s (%d%%) to %s on %s\n", rgb.Hex(), *brightness, formatZoneIDs(targetIDs), backend.Info().DevPath)
	return nil
}

func cmdApply(devicePath string, demo bool) error {
	cfgDir, err := state.ConfigDir()
	if err != nil {
		return err
	}
	st, err := state.Load(cfgDir)
	if err != nil {
		return err
	}
	backend, _, err := openBackend(devicePath, demo, false)
	if err != nil {
		return err
	}
	defer func() { _ = backend.Close() }()

	ensureFactoryBackupIfMissing(cfgDir, backend)
	if err := backend.ApplyZones(st.EffectiveColors()); err != nil {
		return err
	}
	fmt.Printf("Applied saved state (%s) to %s\n", state.StatePath(cfgDir), backend.Info().DevPath)
	return nil
}

func cmdRestore(devicePath string, demo bool, args []string) error {
	cfgDir, err := state.ConfigDir()
	if err != nil {
		return err
	}
	target := state.FactoryBackupPath(cfgDir)
	if len(args) > 0 {
		target = args[0]
	}
	raw, err := os.ReadFile(target)
	if err != nil {
		return fmt.Errorf("read backup %s: %w", target, err)
	}
	backend, _, err := openBackend(devicePath, demo, false)
	if err != nil {
		return err
	}
	defer func() { _ = backend.Close() }()

	if err := backend.RestoreSetup(raw); err != nil {
		return err
	}
	fmt.Printf("Restored 0x50 setup from %s to %s\n", target, backend.Info().DevPath)
	return nil
}

func cmdStatus(devicePath string, demo bool) error {
	cfgDir, err := state.ConfigDir()
	if err != nil {
		return err
	}
	st, stateErr := state.Load(cfgDir)

	if demo {
		mock := msi761.NewMockBackend()
		printStatusReport(mock.Info(), true, cfgDir, st, stateErr)
		return nil
	}

	info, err := msi761.Resolve(devicePath)
	if err != nil {
		return err
	}
	printStatusReport(info, false, cfgDir, st, stateErr)
	return nil
}

func printStatusReport(info msi761.DeviceInfo, isDemo bool, cfgDir string, st state.AppState, stateErr error) {
	access := "read-only (" + info.PermString + ")"
	if info.Writable {
		access = "writable (" + info.PermString + ")"
	}
	if isDemo {
		access = "demo (simulated)"
	}

	fmt.Printf("Board      : %s\n", info.DisplayBoard())
	if info.BoardVendor != "" {
		fmt.Printf("Vendor     : %s\n", info.BoardVendor)
	}
	fmt.Printf("HID Device : %s [%s]\n", info.DevPath, access)
	fmt.Printf("HID ID     : %s (%s)\n", info.HIDID, info.HIDName)
	if info.HIDUniq != "" {
		fmt.Printf("Serial     : %s\n", info.HIDUniq)
	}
	fmt.Printf("Config Dir : %s\n", cfgDir)

	backupPath := state.FactoryBackupPath(cfgDir)
	if _, err := os.Stat(backupPath); err == nil {
		fmt.Printf("Factory 0x50: present (%s)\n", backupPath)
	} else {
		fmt.Printf("Factory 0x50: missing (%s)\n", backupPath)
	}

	if stateErr != nil {
		fmt.Printf("Saved State: warning (%v)\n", stateErr)
	} else {
		fmt.Println("Saved Zones:")
		for _, spec := range msi761.AllZones() {
			zs := st.Zones[spec.ID]
			status := "OFF"
			if zs.Enabled {
				status = "ON "
			}
			label := spec.Label
			if zs.Alias != "" {
				label = fmt.Sprintf("%s (%s)", spec.Label, zs.Alias)
			}
			fmt.Printf("  %-18s : %s %s @ %3d%% (effective %s)\n",
				label, status, zs.Color.Hex(), zs.Brightness, zs.Effective().Hex())
		}
	}
}

func cmdRename(args []string) error {
	fs := flag.NewFlagSet("rename", flag.ContinueOnError)
	clearFlag := fs.Bool("clear", false, "Clear the alias for the specified zone")
	reordered, positional := splitFlagsAndPositional(args, map[string]bool{})
	if err := fs.Parse(reordered); err != nil {
		return err
	}
	positional = append(positional, fs.Args()...)

	var zoneTok, alias string
	switch {
	case *clearFlag && len(positional) == 1:
		zoneTok = positional[0]
		alias = ""
	case !*clearFlag && len(positional) == 2:
		zoneTok = positional[0]
		alias = positional[1]
	default:
		return errors.New("usage: ledtui rename <zone> <alias> | ledtui rename <zone> --clear")
	}

	cfgDir, err := state.ConfigDir()
	if err != nil {
		return err
	}
	st, err := state.Load(cfgDir)
	if err != nil {
		st = state.DefaultState()
	}
	id, ok := st.ResolveZoneToken(zoneTok)
	if !ok {
		return fmt.Errorf("unknown zone or alias %q (valid: jargb1, jargb2, jargb3, jaf)", zoneTok)
	}
	spec, _ := msi761.ZoneSpecByID(id)
	if err := st.SetAlias(id, alias); err != nil {
		return err
	}
	if err := state.Save(cfgDir, st); err != nil {
		return err
	}
	if saved := st.Zones[id].Alias; saved == "" {
		fmt.Printf("Cleared alias for %s\n", spec.Label)
	} else {
		fmt.Printf("Renamed %s to %q\n", spec.Label, saved)
	}
	return nil
}

func printUdevRule() {
	const rule = `SUBSYSTEM=="hidraw", ATTRS{idVendor}=="0db0", ATTRS{idProduct}=="0076", GROUP="wheel", MODE="0660", RUN+="/usr/bin/setfacl -m g:wheel:rw $devnode"`
	fmt.Println("# Save to /etc/udev/rules.d/99-ledtui.rules (grants wheel group read/write access):")
	fmt.Printf("echo '%s' | sudo tee /etc/udev/rules.d/99-ledtui.rules\n", rule)
	fmt.Println("sudo udevadm control --reload-rules && sudo udevadm trigger --action=change --subsystem-match=hidraw")
}

func printSystemdUnit() {
	binPath, err := os.Executable()
	if err != nil || strings.Contains(binPath, "/go-build") {
		binPath = "/usr/local/bin/ledtui"
		if home, herr := os.UserHomeDir(); herr == nil {
			cand := filepath.Join(home, ".local", "bin", "ledtui")
			if _, serr := os.Stat(cand); serr == nil {
				binPath = cand
			}
		}
	}
	cfgDir, err := state.ConfigDir()
	if err != nil {
		cfgDir = "/root/.config/ledtui"
	}
	uName := os.Getenv("USER")
	if uName == "" {
		if u, uerr := user.Current(); uerr == nil {
			uName = u.Username
		}
	}

	fmt.Println("# Save to /etc/systemd/system/ledtui-apply.service to restore saved state (or turn LEDs off) on boot:")
	fmt.Println("sudo tee /etc/systemd/system/ledtui-apply.service <<'EOF'")
	fmt.Println("[Unit]")
	fmt.Println("Description=Apply saved ledtui motherboard RGB state")
	fmt.Println("After=systemd-udev-settle.service")
	fmt.Println("")
	fmt.Println("[Service]")
	fmt.Println("Type=oneshot")
	if uName != "" && uName != "root" {
		fmt.Printf("Environment=XDG_CONFIG_HOME=%s\n", filepath.Dir(cfgDir))
	}
	fmt.Printf("ExecStart=%s apply\n", binPath)
	fmt.Println("# Or replace the line above with `ExecStart=" + binPath + " off` to always turn LEDs off at boot.")
	fmt.Println("")
	fmt.Println("[Install]")
	fmt.Println("WantedBy=multi-user.target")
	fmt.Println("EOF")
	fmt.Println("sudo systemctl daemon-reload && sudo systemctl enable --now ledtui-apply.service")
}

func printUsage() {
	fmt.Print(`ledtui - Motherboard RGB TUI & CLI for MSI Mystic Light (0db0:0076)

Usage:
  ledtui [global flags]                  Launch interactive TUI
  ledtui [global flags] off [options]    Turn off RGB LEDs
  ledtui [global flags] color <RRGGBB>   Set solid RGB color
  ledtui [global flags] apply            Apply saved state.json to hardware
  ledtui [global flags] restore [file]   Restore 290-byte 0x50 backup
  ledtui [global flags] status           Show device, permissions, and saved state
  ledtui rename <zone> <alias|--clear>   Assign or clear a zone alias (used by --zone)
  ledtui udev-rule                       Print rootless udev rule setup commands
  ledtui systemd-unit                    Print boot-time systemd service setup

Global flags:
  --device /dev/hidrawN                  Explicit hidraw device (must be 0db0:0076)
  --demo                                 Use simulated in-memory controller
  --version                              Print version
`)
}

type multiZoneFlag []string

func (m *multiZoneFlag) String() string { return strings.Join(*m, ",") }
func (m *multiZoneFlag) Set(val string) error {
	for _, part := range strings.Split(val, ",") {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			*m = append(*m, trimmed)
		}
	}
	return nil
}

func resolveZoneSelection(st state.AppState, inputs []string) ([]msi761.ZoneID, error) {
	if len(inputs) == 0 {
		all := msi761.AllZones()
		out := make([]msi761.ZoneID, len(all))
		for i, z := range all {
			out[i] = z.ID
		}
		return out, nil
	}
	seen := make(map[msi761.ZoneID]bool)
	var out []msi761.ZoneID
	for _, raw := range inputs {
		id, ok := st.ResolveZoneToken(raw)
		if !ok {
			return nil, fmt.Errorf("unknown zone or alias %q (valid: jargb1, jargb2, jargb3, jaf)", raw)
		}
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out, nil
}

func formatZoneIDs(ids []msi761.ZoneID) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = string(id)
	}
	return strings.Join(parts, ", ")
}

func splitFlagsAndPositional(args []string, valueFlags map[string]bool) (flagArgs []string, posArgs []string) {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if strings.HasPrefix(arg, "-") {
			flagArgs = append(flagArgs, arg)
			if !strings.Contains(arg, "=") && valueFlags[arg] && i+1 < len(args) {
				i++
				flagArgs = append(flagArgs, args[i])
			}
		} else {
			posArgs = append(posArgs, arg)
		}
	}
	return flagArgs, posArgs
}
