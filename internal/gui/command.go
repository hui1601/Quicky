package gui

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	quicky "github.com/hui1601/Quicky/lib"
)

// Command is a validated user command. Device commands implement Apply; the
// refresh commands below are dispatched by Session instead.
type Command interface {
	Name() string
	Apply(*quicky.Client) error
	Describe() string
}

// refreshCommand marks a command that updates local state by reading the
// device, rather than writing to it.
type refreshCommand interface {
	Command
	refresh(*Session) error
}

var (
	ErrNotConnected     = errors.New("no device connected")
	ErrConnecting       = errors.New("cannot scan while connecting")
	ErrConnectBusy      = errors.New("a connection attempt is already in progress")
	ErrAlreadyConnected = errors.New("a device is already connected; disconnect first")
	ErrShuttingDown     = errors.New("server is shutting down")
	ErrAddressRequired  = errors.New("address is required")
	ErrAddressTooLong   = errors.New("address is too long")

	errRefreshOnly = errors.New("refresh commands are handled by the session")
)

type ancCommand struct {
	mode quicky.NoiseCancelMode
}

func (c ancCommand) Name() string { return "anc" }
func (c ancCommand) Apply(client *quicky.Client) error {
	return client.SetNoiseCancelMode(c.mode)
}
func (c ancCommand) Describe() string { return fmt.Sprintf("anc (%d)", c.mode) }

type ancCustomCommand struct {
	scene byte
	level byte
	depth byte
}

func (c ancCustomCommand) Name() string { return "anc-custom" }
func (c ancCustomCommand) Apply(client *quicky.Client) error {
	return client.SetANCSetting(c.scene, c.level, c.depth)
}
func (c ancCustomCommand) Describe() string {
	return fmt.Sprintf("anc-custom (scene=%d level=%d depth=%d)", c.scene, c.level, c.depth)
}

type latencyCommand struct {
	on bool
}

func (c latencyCommand) Name() string { return "latency" }
func (c latencyCommand) Apply(client *quicky.Client) error {
	return client.SetLowLatency(c.on)
}
func (c latencyCommand) Describe() string { return fmt.Sprintf("latency %t", c.on) }

type volumeCommand struct {
	left  byte
	right byte
}

func (c volumeCommand) Name() string { return "volume" }
func (c volumeCommand) Apply(client *quicky.Client) error {
	return client.SetVolume(c.left, c.right)
}
func (c volumeCommand) Describe() string {
	return fmt.Sprintf("volume L=%d R=%d", c.left, c.right)
}

type renameCommand struct {
	name string
}

func (c renameCommand) Name() string { return "rename" }
func (c renameCommand) Apply(client *quicky.Client) error {
	return client.SetName(c.name)
}
func (c renameCommand) Describe() string { return "rename to " + c.name }

type resetCommand struct{}

func (resetCommand) Name() string                      { return "reset" }
func (resetCommand) Apply(client *quicky.Client) error { return client.ResetDefault() }
func (resetCommand) Describe() string                  { return "reset" }

type monitoringCommand struct {
	value byte
}

func (c monitoringCommand) Name() string { return "monitoring" }
func (c monitoringCommand) Apply(client *quicky.Client) error {
	return client.SetMonitoring(c.value)
}
func (c monitoringCommand) Describe() string { return fmt.Sprintf("monitoring (%d)", c.value) }

type batteryRefresh struct{}

func (batteryRefresh) Name() string                   { return "battery" }
func (batteryRefresh) Apply(*quicky.Client) error     { return errRefreshOnly }
func (batteryRefresh) Describe() string               { return "battery refresh" }
func (batteryRefresh) refresh(session *Session) error { return session.refreshBattery() }

type versionRefresh struct{}

func (versionRefresh) Name() string                   { return "version" }
func (versionRefresh) Apply(*quicky.Client) error     { return errRefreshOnly }
func (versionRefresh) Describe() string               { return "version refresh" }
func (versionRefresh) refresh(session *Session) error { return session.refreshVersion() }

type allRefresh struct{}

func (allRefresh) Name() string               { return "refresh" }
func (allRefresh) Apply(*quicky.Client) error { return errRefreshOnly }
func (allRefresh) Describe() string           { return "battery and version refresh" }
func (allRefresh) refresh(session *Session) error {
	return joinRefreshErrors(session.refreshBattery(), session.refreshVersion())
}

func joinRefreshErrors(batteryErr, versionErr error) error {
	if errors.Is(batteryErr, ErrNotConnected) && errors.Is(versionErr, ErrNotConnected) {
		return ErrNotConnected
	}
	return errors.Join(batteryErr, versionErr)
}

// ParseVendor maps a vendor name to the library vendor type. An empty name or
// "default" uses def; an unknown vendor falls back to the standard protocol.
func ParseVendor(name string, def quicky.VendorType) (quicky.VendorType, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" || name == "default" {
		if def == quicky.VendorUnknown {
			return quicky.VendorStandard, nil
		}
		return def, nil
	}
	switch name {
	case "standard", "qcy", "unknown":
		return quicky.VendorStandard, nil
	case "jl", "jieli":
		return quicky.VendorJL, nil
	case "jl-new", "jieli-new", "jlnew":
		return quicky.VendorJLNew, nil
	case "zr", "zhongke":
		return quicky.VendorZR, nil
	case "bes":
		return quicky.VendorBES, nil
	case "wuqi":
		return quicky.VendorWuqi, nil
	case "airoha":
		return quicky.VendorAiroha, nil
	case "xiaomi":
		return quicky.VendorXiaomi, nil
	default:
		return quicky.VendorUnknown, fmt.Errorf("unknown vendor %q", name)
	}
}

// ValidateCommand checks a command name and its string arguments and returns a
// normalized command. It performs no I/O.
func ValidateCommand(name string, args []string) (Command, error) {
	name = normalizeCommandName(name)
	switch name {
	case "anc":
		return parseANCCommand(args)
	case "anc-custom":
		return parseANCCustomCommand(args)
	case "latency":
		return parseLatencyCommand(args)
	case "volume":
		return parseVolumeCommand(args)
	case "rename":
		return parseRenameCommand(args)
	case "monitoring":
		return parseMonitoringCommand(args)
	case "reset", "battery", "version", "refresh":
		return parseNoArgCommand(name, args)
	default:
		return nil, fmt.Errorf("unknown command %q", name)
	}
}

func normalizeCommandName(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	name = strings.ReplaceAll(name, "_", "-")
	switch name {
	case "low-latency", "lowlatency", "game-mode":
		return "latency"
	case "noise-cancel", "noise-cancellation", "noise":
		return "anc"
	default:
		return name
	}
}

func parseANCCommand(args []string) (Command, error) {
	if len(args) != 1 {
		return nil, errors.New("anc requires one mode: off, anc, outdoor, transparency")
	}
	var mode quicky.NoiseCancelMode
	switch strings.ToLower(strings.TrimSpace(args[0])) {
	case "off":
		mode = quicky.NoiseCancelOff
	case "anc":
		mode = quicky.NoiseCancelANC
	case "outdoor":
		mode = quicky.NoiseCancelOutdoor
	case "transparency":
		mode = quicky.NoiseCancelTransparency
	default:
		return nil, fmt.Errorf("invalid anc mode %q", args[0])
	}
	return ancCommand{mode: mode}, nil
}

func parseANCCustomCommand(args []string) (Command, error) {
	if len(args) < 2 || len(args) > 3 {
		return nil, errors.New("anc-custom requires scene, level, and optional depth")
	}
	scene, maxLevel, err := parseANCScene(args[0])
	if err != nil {
		return nil, err
	}
	level, err := parseRange("level", args[1], 1, maxLevel)
	if err != nil {
		return nil, err
	}
	depth := byte(0)
	if len(args) == 3 {
		depth, err = parseRange("depth", args[2], 0, 254)
		if err != nil {
			return nil, err
		}
	}
	return ancCustomCommand{scene: scene, level: level, depth: depth}, nil
}

func parseANCScene(raw string) (byte, int, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "silent":
		return 0x02, 3, nil
	case "working":
		return 0x03, 3, nil
	case "noisy":
		return 0x04, 3, nil
	case "transparency":
		return 0x0A, 7, nil
	default:
		return 0, 0, fmt.Errorf("invalid anc scene %q", raw)
	}
}

func parseLatencyCommand(args []string) (Command, error) {
	if len(args) != 1 {
		return nil, errors.New("latency requires on or off")
	}
	on, err := parseOnOff(args[0])
	if err != nil {
		return nil, err
	}
	return latencyCommand{on: on}, nil
}

func parseVolumeCommand(args []string) (Command, error) {
	if len(args) != 2 {
		return nil, errors.New("volume requires left and right levels (0-100)")
	}
	left, err := parseRange("left volume", args[0], 0, 100)
	if err != nil {
		return nil, err
	}
	right, err := parseRange("right volume", args[1], 0, 100)
	if err != nil {
		return nil, err
	}
	return volumeCommand{left: left, right: right}, nil
}

func parseRenameCommand(args []string) (Command, error) {
	if len(args) == 0 {
		return nil, errors.New("rename requires a name")
	}
	name := strings.TrimSpace(strings.Join(args, " "))
	if name == "" {
		return nil, errors.New("name must not be empty")
	}
	if utf8.RuneCountInString(name) > 30 || len(name) > 60 {
		return nil, errors.New("name must be at most 30 characters")
	}
	if !utf8.ValidString(name) {
		return nil, errors.New("name must be valid UTF-8")
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return nil, errors.New("name must not contain control characters")
		}
	}
	return renameCommand{name: name}, nil
}

func parseMonitoringCommand(args []string) (Command, error) {
	if len(args) != 1 {
		return nil, errors.New("monitoring requires one value (0-255)")
	}
	value, err := parseRange("monitoring value", args[0], 0, 255)
	if err != nil {
		return nil, err
	}
	return monitoringCommand{value: value}, nil
}

func parseNoArgCommand(name string, args []string) (Command, error) {
	if len(args) != 0 {
		return nil, fmt.Errorf("%s takes no arguments", name)
	}
	switch name {
	case "reset":
		return resetCommand{}, nil
	case "battery":
		return batteryRefresh{}, nil
	case "version":
		return versionRefresh{}, nil
	case "refresh":
		return allRefresh{}, nil
	default:
		return nil, fmt.Errorf("unknown command %q", name)
	}
}

func parseRange(label, raw string, min, max int) (byte, error) {
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer", label)
	}
	if n < min || n > max {
		return 0, fmt.Errorf("%s must be between %d and %d", label, min, max)
	}
	return byte(n), nil
}

func parseOnOff(raw string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "on", "true", "1", "enable", "enabled":
		return true, nil
	case "off", "false", "0", "disable", "disabled":
		return false, nil
	default:
		return false, fmt.Errorf("expected on or off, got %q", raw)
	}
}
