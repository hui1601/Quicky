package tui

import (
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	quicky "github.com/hui1601/Quicky/lib"
)

const (
	defaultWidth    = 100
	defaultHeight   = 30
	eventLogLimit   = 200
	minSplitWidth   = 64
	sidebarOuter    = 20
	compactSidebar  = 16
	unknownValue    = "—"
	eqBandCount     = 10
	eqCustomIndex   = 2
	eqMasterGain    = 0
	eqGainMin       = -1200
	eqGainMax       = 1200
	eqGainStep      = 50
	volumeMin       = 0
	volumeMax       = 100
	volumeStep      = 5
	ancDepthMax     = 254
	ancSceneSilent  = 2
	ancSceneWorking = 3
	ancSceneNoisy   = 4
	ancSceneTrans   = 10
)

// screen identifies one top-level panel.
type screen int

const (
	screenDashboard screen = iota
	screenDevices
	screenNoise
	screenAudio
	screenToggles
	screenEvents
	screenCount
)

var screenTitles = [...]string{
	"Dashboard",
	"Devices",
	"Noise",
	"Audio",
	"Toggles",
	"Events",
}

func (s screen) title() string {
	if int(s) < 0 || int(s) >= len(screenTitles) {
		return "Unknown"
	}
	return screenTitles[s]
}

// connStatus is the transport state shown in the header.
type connStatus int

const (
	statusDisconnected connStatus = iota
	statusScanning
	statusConnecting
	statusDisconnecting
	statusConnected
)

func (s connStatus) String() string {
	switch s {
	case statusScanning:
		return "scanning"
	case statusConnecting:
		return "connecting"
	case statusDisconnecting:
		return "disconnecting"
	case statusConnected:
		return "connected"
	default:
		return "disconnected"
	}
}

// batteryCell is one earbud or case level. Known stays false until the
// device (or an explicit write we issued) reports it.
type batteryCell struct {
	Level    int
	Charging bool
	Known    bool
}

type batteryView struct {
	Left  batteryCell
	Right batteryCell
	Case  batteryCell
}

func batteryFromDevice(b quicky.Battery) batteryView {
	return batteryView{
		Left:  batteryCell{Level: int(b.Left.Level), Charging: b.Left.Charging, Known: true},
		Right: batteryCell{Level: int(b.Right.Level), Charging: b.Right.Charging, Known: true},
		Case:  batteryCell{Level: int(b.Case.Level), Charging: b.Case.Charging, Known: true},
	}
}

type versionView struct {
	Left  string
	Right string
	Known bool
}

func versionFromDevice(v quicky.Version) versionView {
	return versionView{Left: v.Left, Right: v.Right, Known: true}
}

// deviceInfo is the identity of the current or last target.
type deviceInfo struct {
	Address string
	Name    string
	Model   string
	Vendor  string
}

// noiseState is the noise-control form. ModeKnown is false until a write
// succeeds or the device reports a mode.
type noiseState struct {
	Selected  int
	Mode      quicky.NoiseCancelMode
	ModeKnown bool
	Scene     int
	Level     int
	Depth     int
}

const (
	noiseRowOff = iota
	noiseRowANC
	noiseRowOutdoor
	noiseRowTransparency
	noiseRowScene
	noiseRowLevel
	noiseRowDepth
	noiseRowApply
	noiseRowCount
)

var noiseModes = [...]struct {
	Label string
	Mode  quicky.NoiseCancelMode
}{
	{"Off", quicky.NoiseCancelOff},
	{"ANC", quicky.NoiseCancelANC},
	{"Outdoor", quicky.NoiseCancelOutdoor},
	{"Transparency", quicky.NoiseCancelTransparency},
}

func (n *noiseState) move(delta int) {
	n.Selected = clampInt(n.Selected+delta, 0, noiseRowCount-1)
}

func (n *noiseState) adjust(delta int) {
	switch n.Selected {
	case noiseRowScene:
		n.Scene = cycleScene(n.Scene, delta)
		n.Level = clampInt(n.Level, 1, maxANCLevel(n.Scene))
	case noiseRowLevel:
		n.Level = clampInt(n.Level+delta, 1, maxANCLevel(n.Scene))
	case noiseRowDepth:
		n.Depth = clampInt(n.Depth+delta, 0, ancDepthMax)
	}
}

func maxANCLevel(scene int) int {
	if scene == ancSceneTrans {
		return 7
	}
	return 3
}

func cycleScene(scene, delta int) int {
	scenes := [...]int{ancSceneSilent, ancSceneWorking, ancSceneNoisy, ancSceneTrans}
	index := 0
	for i, candidate := range scenes {
		if candidate == scene {
			index = i
			break
		}
	}
	index = (index + delta) % len(scenes)
	if index < 0 {
		index += len(scenes)
	}
	return scenes[index]
}

// audioState is the game/volume/EQ panel. Volume stays unknown until set.
type audioState struct {
	Selected    int
	Game        toggleState
	VolumeLeft  int
	VolumeRight int
	VolumeKnown bool
	EQ          eqState
}

const (
	audioRowGame = iota
	audioRowVolumeLeft
	audioRowVolumeRight
	audioRowFirstBand
	audioRowWriteEQ
	audioRowCount = audioRowFirstBand + eqBandCount + 1
)

func (a *audioState) move(delta int) {
	a.Selected = clampInt(a.Selected+delta, 0, audioRowCount-1)
}

func (a *audioState) bandIndex() (int, bool) {
	index := a.Selected - audioRowFirstBand
	if index < 0 || index >= eqBandCount {
		return 0, false
	}
	return index, true
}

func (a *audioState) adjust(delta int) {
	switch {
	case a.Selected == audioRowGame:
		return
	case a.Selected == audioRowVolumeLeft:
		a.VolumeLeft = clampInt(a.VolumeLeft+delta*volumeStep, volumeMin, volumeMax)
	case a.Selected == audioRowVolumeRight:
		a.VolumeRight = clampInt(a.VolumeRight+delta*volumeStep, volumeMin, volumeMax)
	default:
		if band, ok := a.bandIndex(); ok {
			a.EQ.Gains[band] = clampInt(a.EQ.Gains[band]+delta*eqGainStep, eqGainMin, eqGainMax)
		}
	}
}

type eqState struct {
	Gains      [eqBandCount]int
	FromDevice bool
}

// toggleKind names one device toggle.
type toggleKind int

const (
	toggleLDAC toggleKind = iota
	toggleSpatial
	toggleAdaptiveEQ
	toggleFocus
	toggleSleep
	toggleInEar
	toggleLED
	toggleWearing
	toggleCount
)

type toggleMeta struct {
	Name string
	Help string
}

func (k toggleKind) meta() toggleMeta {
	switch k {
	case toggleLDAC:
		return toggleMeta{"LDAC", "hi-res codec"}
	case toggleSpatial:
		return toggleMeta{"Spatial audio", "virtual surround"}
	case toggleAdaptiveEQ:
		return toggleMeta{"Adaptive EQ", "auto tuning"}
	case toggleFocus:
		return toggleMeta{"Focus mode", "voice focus"}
	case toggleSleep:
		return toggleMeta{"Sleep mode", "low-power idle"}
	case toggleInEar:
		return toggleMeta{"In-ear detection", "auto pause"}
	case toggleLED:
		return toggleMeta{"LED switch", "case/bud lights"}
	case toggleWearing:
		return toggleMeta{"Wearing detection", "removal behavior"}
	default:
		return toggleMeta{"Unknown", ""}
	}
}

type toggleState struct {
	Known bool
	On    bool
}

type toggleSet struct {
	Cells [toggleCount]toggleState
}

func (t toggleSet) get(kind toggleKind) toggleState {
	if kind < 0 || kind >= toggleCount {
		return toggleState{}
	}
	return t.Cells[kind]
}

func (t *toggleSet) set(kind toggleKind, on bool) {
	if kind < 0 || kind >= toggleCount {
		return
	}
	t.Cells[kind] = toggleState{Known: true, On: on}
}

func (t *toggleSet) clear() {
	*t = toggleSet{}
}

// logEntry is one app action or device event.
type logEntry struct {
	At      time.Time
	Source  string
	Kind    string
	CmdID   byte
	HasCmd  bool
	Summary string
	Raw     string
	Err     string
}

type eventState struct {
	Entries []logEntry
	Offset  int
	Follow  bool
}

func (e *eventState) add(entry logEntry) {
	e.Entries = append(e.Entries, entry)
	if len(e.Entries) > eventLogLimit {
		e.Entries = append([]logEntry(nil), e.Entries[len(e.Entries)-eventLogLimit:]...)
	}
	if e.Follow {
		e.Offset = 0
	}
}

func (e *eventState) clear() {
	e.Entries = nil
	e.Offset = 0
	e.Follow = true
}

func (e *eventState) scroll(delta, visible int) {
	maxOffset := 0
	if len(e.Entries) > visible {
		maxOffset = len(e.Entries) - visible
	}
	e.Offset = clampInt(e.Offset+delta, 0, maxOffset)
	e.Follow = e.Offset == 0
}

// editorState drives the single-line numeric/text input.
type editKind int

const (
	editRename editKind = iota
	editVolumeLeft
	editVolumeRight
	editEQGain
	editANCLevel
	editANCDepth
	editANCScene
)

type editorState struct {
	Kind          editKind
	Band          int
	Title         string
	Hint          string
	Value         string
	Err           string
	ReplaceOnType bool
}

type confirmState struct {
	Title  string
	Body   string
	Action mutation
}

// Options configures a new model.
type Options struct {
	Address string
	Vendor  quicky.VendorType
	Plain   bool
	Width   int
	Height  int
}

// Model is the Bubble Tea application state. All mutable UI state lives here
// and is only touched from Update/View on the UI goroutine.
type Model struct {
	session *Session
	styles  styles

	width  int
	height int
	screen screen

	status       connStatus
	errBanner    string
	device       deviceInfo
	battery      batteryView
	version      versionView
	scan         scanState
	noise        noiseState
	audio        audioState
	toggles      toggleSet
	events       eventState
	togglesIndex int
	helpOpen     bool
	confirm      confirmState
	confirmOpen  bool
	editor       editorState
	editorOpen   bool

	initialTarget *connectTarget
}

// NewModel constructs a disconnected dashboard, optionally with an initial
// connection target from --device.
func NewModel(session *Session, opts Options) Model {
	m := Model{
		session: session,
		styles:  newStyles(opts.Plain),
		width:   opts.Width,
		height:  opts.Height,
		screen:  screenDashboard,
		status:  statusDisconnected,
		noise:   noiseState{Scene: ancSceneSilent, Level: 1},
		audio:   audioState{VolumeLeft: 50, VolumeRight: 50},
		events:  eventState{Follow: true},
	}
	m.device.Vendor = opts.Vendor.String()
	if opts.Address != "" {
		m.device.Address = opts.Address
		m.status = statusConnecting
		m.initialTarget = &connectTarget{address: opts.Address, vendor: opts.Vendor}
		m.addAppLog("connect", "connecting to "+opts.Address)
	}
	return m
}

// Snapshot renders one fixed-size frame without starting a program.
func (m Model) Snapshot(width, height int) string {
	if width <= 0 {
		width = defaultWidth
	}
	if height <= 0 {
		height = defaultHeight
	}
	m.width, m.height = width, height
	return m.View()
}

// Init starts the session update pump and an optional initial connect.
func (m Model) Init() tea.Cmd {
	var cmds []tea.Cmd
	if m.session != nil {
		cmds = append(cmds, waitForUpdateCmd(m.session))
	}
	if m.initialTarget != nil {
		cmds = append(cmds, connectCmd(m.session, *m.initialTarget))
	}
	if len(cmds) == 0 {
		return nil
	}
	return tea.Batch(cmds...)
}

func (m Model) connected() bool {
	return m.status == statusConnected
}

func (m Model) contentHeight() int {
	height := m.height
	if height <= 0 {
		height = defaultHeight
	}
	reserved := 3 // header + footer + panel borders
	if m.errBanner != "" {
		reserved++
	}
	return maxInt(3, height-reserved-2)
}

func (m *Model) addAppLog(kind, summary string) {
	m.events.add(logEntry{
		At:      time.Now(),
		Source:  "app",
		Kind:    kind,
		Summary: summary,
	})
}

func (m *Model) setError(message string) {
	m.errBanner = message
	m.addAppLog("error", message)
}

func (m *Model) clearError() {
	m.errBanner = ""
}

func (m *Model) disconnectState() {
	m.battery = batteryView{}
	m.version = versionView{}
	m.noise.ModeKnown = false
	m.audio.VolumeKnown = false
	m.audio.Game = toggleState{}
	m.toggles.clear()
	m.audio.EQ.FromDevice = false
}

func (m *Model) absorbEvent(event quicky.Event) {
	switch value := event.Parsed.(type) {
	case quicky.Battery:
		m.battery = batteryFromDevice(value)
	case quicky.Version:
		m.version = versionFromDevice(value)
	case quicky.NoiseCancelMode:
		m.noise.Mode = value
		m.noise.ModeKnown = true
	}
}

func clampInt(value, low, high int) int {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// window returns the visible slice bounds around selected.
func window(selected, total, visible int) (int, int) {
	if visible <= 0 || total <= 0 {
		return 0, 0
	}
	if visible >= total {
		return 0, total
	}
	start := selected - visible/2
	if start < 0 {
		start = 0
	}
	if start+visible > total {
		start = total - visible
	}
	return start, start + visible
}

func sceneLabel(scene int) string {
	switch scene {
	case ancSceneSilent:
		return "Silent"
	case ancSceneWorking:
		return "Working"
	case ancSceneNoisy:
		return "Noisy"
	case ancSceneTrans:
		return "Transparency"
	default:
		return fmt.Sprintf("0x%02X", scene)
	}
}
