package tui

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"

	quicky "github.com/hui1601/Quicky/lib"
)

// mutation is a validated state change. Execute sends it to the device,
// Apply folds an accepted write into the model, and RefreshesAfter reports
// whether the reducer must reload device state.
type mutation interface {
	Label() string
	Execute(*quicky.Client) error
	Apply(*Model)
	RefreshesAfter() bool
}

// noRefresh is embedded by mutations that do not trigger a reload.
type noRefresh struct{}

func (noRefresh) RefreshesAfter() bool { return false }

type noiseModeMutation struct {
	noRefresh
	mode  quicky.NoiseCancelMode
	label string
}

func (m noiseModeMutation) Label() string { return m.label }

func (m noiseModeMutation) Execute(client *quicky.Client) error {
	return client.SetNoiseCancelMode(m.mode)
}

func (m noiseModeMutation) Apply(model *Model) {
	model.noise.Mode = m.mode
	model.noise.ModeKnown = true
}

type ancCustomMutation struct {
	noRefresh
	scene int
	level int
	depth int
}

func (m ancCustomMutation) Label() string {
	return fmt.Sprintf("anc custom scene=%s level=%d depth=%d",
		sceneLabel(m.scene), m.level, m.depth)
}

func (m ancCustomMutation) Execute(client *quicky.Client) error {
	return client.SetANCSetting(byte(m.scene), byte(m.level), byte(m.depth))
}

func (m ancCustomMutation) Apply(model *Model) {
	model.noise.Scene = m.scene
	model.noise.Level = m.level
	model.noise.Depth = m.depth
}

type gameModeMutation struct {
	noRefresh
	on bool
}

func (m gameModeMutation) Label() string {
	return fmt.Sprintf("game mode %t", m.on)
}

func (m gameModeMutation) Execute(client *quicky.Client) error {
	return client.SetLowLatency(m.on)
}

func (m gameModeMutation) Apply(model *Model) {
	model.audio.Game = toggleState{Known: true, On: m.on}
}

type volumeMutation struct {
	noRefresh
	left  int
	right int
}

func (m volumeMutation) Label() string {
	return fmt.Sprintf("volume L=%d R=%d", m.left, m.right)
}

func (m volumeMutation) Execute(client *quicky.Client) error {
	return client.SetVolume(byte(m.left), byte(m.right))
}

func (m volumeMutation) Apply(model *Model) {
	model.audio.VolumeLeft = m.left
	model.audio.VolumeRight = m.right
	model.audio.VolumeKnown = true
}

type toggleMutation struct {
	noRefresh
	kind toggleKind
	on   bool
}

func (m toggleMutation) Label() string {
	return fmt.Sprintf("%s %t", m.kind.meta().Name, m.on)
}

func (m toggleMutation) Execute(client *quicky.Client) error {
	return executeToggle(client, m.kind, m.on)
}

func (m toggleMutation) Apply(model *Model) {
	model.toggles.set(m.kind, m.on)
}

type renameMutation struct {
	noRefresh
	name string
}

func (m renameMutation) Label() string { return "rename to " + m.name }

func (m renameMutation) Execute(client *quicky.Client) error {
	return client.SetName(m.name)
}

func (m renameMutation) Apply(model *Model) {
	model.device.Name = m.name
}

type resetMutation struct {
	noRefresh
}

func (m resetMutation) Label() string { return "reset to defaults" }

func (m resetMutation) Execute(client *quicky.Client) error {
	return client.ResetDefault()
}

func (m resetMutation) Apply(model *Model) {
	model.disconnectState()
}

func (m resetMutation) RefreshesAfter() bool { return true }

type eqWriteMutation struct {
	noRefresh
	gains [eqBandCount]int
}

func (m eqWriteMutation) Label() string {
	return fmt.Sprintf("custom EQ write (%d bands)", eqBandCount)
}

func (m eqWriteMutation) Execute(client *quicky.Client) error {
	return client.SetEQV2(eqCustomIndex, eqMasterGain, eqBands(m.gains))
}

func (m eqWriteMutation) Apply(model *Model) {
	model.audio.EQ.Gains = m.gains
	model.audio.EQ.FromDevice = false
}

func executeToggle(client *quicky.Client, kind toggleKind, on bool) error {
	switch kind {
	case toggleLDAC:
		return client.SetLDAC(on)
	case toggleSpatial:
		return client.SetSpatialAudio(on)
	case toggleAdaptiveEQ:
		return client.SetAdaptiveEQ(on)
	case toggleFocus:
		return client.SetFocusMode(on)
	case toggleSleep:
		return client.SetSleepMode(on)
	case toggleInEar:
		return client.SetInEarDetection(on)
	case toggleLED:
		return client.SetLEDSwitch(on)
	case toggleWearing:
		// Music/ANC indices follow the reference app defaults for the
		// plain removal behavior (pause / transparency, tone off).
		return client.SetWearingDetection(on, 1, 1)
	default:
		return errors.New("unknown toggle")
	}
}

func eqBands(gains [eqBandCount]int) []quicky.EQBand {
	bands := make([]quicky.EQBand, 0, eqBandCount)
	for i, gain := range gains {
		bands = append(bands, quicky.EQBand{
			Freq:     eqFrequencies[i],
			Gain:     int16(clampInt(gain, eqGainMin, eqGainMax)),
			Q:        eqQs[i],
			BandType: 2,
		})
	}
	return bands
}

var eqFrequencies = [eqBandCount]uint16{31, 62, 125, 250, 500, 1000, 2000, 4000, 8000, 16000}
var eqQs = [eqBandCount]uint16{150, 150, 150, 150, 200, 300, 300, 300, 300, 300}

func newNoiseModeMutation(mode quicky.NoiseCancelMode) mutation {
	label := "noise unknown"
	for _, candidate := range noiseModes {
		if candidate.Mode == mode {
			label = "noise " + candidate.Label
			break
		}
	}
	return noiseModeMutation{mode: mode, label: label}
}

func newANCCustomMutation(scene, level, depth int) (mutation, error) {
	if level < 1 || level > maxANCLevel(scene) {
		return nil, fmt.Errorf("level must be between 1 and %d for %s", maxANCLevel(scene), sceneLabel(scene))
	}
	if depth < 0 || depth > ancDepthMax {
		return nil, fmt.Errorf("depth must be between 0 and %d", ancDepthMax)
	}
	return ancCustomMutation{scene: scene, level: level, depth: depth}, nil
}

func newGameModeMutation(on bool) mutation {
	return gameModeMutation{on: on}
}

func newVolumeMutation(left, right int) (mutation, error) {
	if left < volumeMin || left > volumeMax {
		return nil, fmt.Errorf("left volume must be %d-%d", volumeMin, volumeMax)
	}
	if right < volumeMin || right > volumeMax {
		return nil, fmt.Errorf("right volume must be %d-%d", volumeMin, volumeMax)
	}
	return volumeMutation{left: left, right: right}, nil
}

func newToggleMutation(kind toggleKind, on bool) mutation {
	return toggleMutation{kind: kind, on: on}
}

func newRenameMutation(name string) (mutation, error) {
	trimmed, err := validateName(name)
	if err != nil {
		return nil, err
	}
	return renameMutation{name: trimmed}, nil
}

func newResetMutation() mutation {
	return resetMutation{}
}

func newEQWriteMutation(gains [eqBandCount]int) mutation {
	return eqWriteMutation{gains: gains}
}

func validateName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return "", errors.New("name must not be empty")
	}
	if utf8.RuneCountInString(name) > 30 || len(name) > 60 {
		return "", errors.New("name must be at most 30 characters")
	}
	if !utf8.ValidString(name) {
		return "", errors.New("name must be valid UTF-8")
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return "", errors.New("name must not contain control characters")
		}
	}
	return name, nil
}

// parseNumber validates a plain integer in an inclusive range.
func parseNumber(raw string, low, high int) (int, error) {
	value, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return 0, errors.New("enter a whole number")
	}
	if value < low || value > high {
		return 0, fmt.Errorf("must be between %d and %d", low, high)
	}
	return value, nil
}

// parseGain parses dB with one optional decimal into dB*100 units.
func parseGain(raw string) (int, error) {
	text := strings.TrimSpace(raw)
	if text == "" {
		return 0, errors.New("enter a gain in dB")
	}
	value, err := strconv.ParseFloat(text, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, errors.New("enter a number such as -3.5")
	}
	scaled := int(math.Round(value * 100))
	if scaled < eqGainMin || scaled > eqGainMax {
		return 0, fmt.Errorf("gain must be between %d and %d dB", eqGainMin/100, eqGainMax/100)
	}
	return scaled, nil
}

func formatGainDB(scaled int) string {
	sign := "+"
	value := scaled
	if value < 0 {
		sign = "-"
		value = -value
	}
	return fmt.Sprintf("%s%d.%d dB", sign, value/100, (value%100)/10)
}

// Command builders: all BLE work happens inside these closures.

func waitForUpdateCmd(session *Session) tea.Cmd {
	if session == nil {
		return nil
	}
	return func() tea.Msg {
		select {
		case msg := <-session.Updates():
			return msg
		case <-session.Done():
			return nil
		}
	}
}

func applyMutationCmd(session *Session, mut mutation) tea.Cmd {
	return func() tea.Msg {
		if session == nil {
			return actionDoneMsg{mutation: mut, err: errNotConnected}
		}
		err := session.Apply(func(client *quicky.Client) error {
			return mut.Execute(client)
		})
		return actionDoneMsg{mutation: mut, err: err}
	}
}

func connectCmd(session *Session, target connectTarget) tea.Cmd {
	return func() tea.Msg {
		if session == nil {
			return connectFailedMsg{target: target, err: errNotConnected}
		}
		vendor, err := session.Connect(target)
		if err != nil {
			return connectFailedMsg{target: target, err: err}
		}
		return connectedMsg{target: target, vendor: vendor}
	}
}

func disconnectCmd(session *Session) tea.Cmd {
	return func() tea.Msg {
		if session == nil {
			return disconnectedMsg{err: errNotConnected}
		}
		return disconnectedMsg{err: session.Disconnect()}
	}
}

func startScanCmd(session *Session) tea.Cmd {
	return func() tea.Msg {
		if session == nil {
			return scanStartFailedMsg{err: errNotConnected}
		}
		if err := session.StartScan(); err != nil {
			return scanStartFailedMsg{err: err}
		}
		return nil
	}
}

func stopScanCmd(session *Session) tea.Cmd {
	return func() tea.Msg {
		if session != nil {
			session.StopScan()
		}
		return nil
	}
}

func readBatteryCmd(session *Session) tea.Cmd {
	return func() tea.Msg {
		var battery quicky.Battery
		err := applyRead(session, func(client *quicky.Client) error {
			var readErr error
			battery, readErr = client.ReadBattery()
			return readErr
		})
		return batteryReadMsg{battery: battery, err: err}
	}
}

func readVersionCmd(session *Session) tea.Cmd {
	return func() tea.Msg {
		var version quicky.Version
		err := applyRead(session, func(client *quicky.Client) error {
			var readErr error
			version, readErr = client.ReadVersion()
			return readErr
		})
		return versionReadMsg{version: version, err: err}
	}
}

func readStateCharacteristicCmd(session *Session, label string, settings bool) tea.Cmd {
	return func() tea.Msg {
		var raw []byte
		err := applyRead(session, func(client *quicky.Client) error {
			var readErr error
			if settings {
				raw, readErr = client.ReadSettings()
			} else {
				raw, readErr = client.ReadState()
			}
			return readErr
		})
		return stateReadMsg{label: label, raw: raw, err: err}
	}
}

func readEQCmd(session *Session) tea.Cmd {
	return func() tea.Msg {
		var gains []int
		err := applyRead(session, func(client *quicky.Client) error {
			raw, readErr := client.ReadEQRaw()
			if readErr != nil {
				return readErr
			}
			parsed, parseErr := quicky.ParseEQCharacteristic(raw)
			if parseErr != nil {
				return parseErr
			}
			gains = make([]int, 0, len(parsed.Gains))
			for _, gain := range parsed.Gains {
				gains = append(gains, int(math.Round(gain*100)))
			}
			return nil
		})
		return eqReadMsg{gains: gains, err: err}
	}
}

func applyRead(session *Session, read func(*quicky.Client) error) error {
	if session == nil {
		return errNotConnected
	}
	return session.Apply(read)
}
