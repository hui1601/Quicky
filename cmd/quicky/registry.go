package main

import quicky "github.com/hui1601/Quicky/lib"

// deviceCommands is the single source of truth for the device command
// surface. Help output is generated from this table (see usage.go), and
// helpers_test.go checks that no entry can drift out of the help groups.
var deviceCommands = map[string]deviceCommand{
	"info":    {usage: "info", summary: "Show firmware version and battery levels", build: infoCommand},
	"version": {usage: "version", summary: "Show firmware version", build: versionCommand},
	"battery": {usage: "battery", summary: "Show battery levels", build: batteryCommand},
	"caps":    {usage: "caps", summary: "Show negotiated link limits and protocol capabilities", build: capsCommand},

	"anc":         {usage: "anc <off|anc|outdoor|transparency>", summary: "Set noise cancellation mode", build: ancCommand},
	"anc-custom":  {usage: "anc-custom <scene> <level> [depth]", summary: "Set custom ANC scene (silent, working, noisy, transparency)", build: ancCustomCommand},
	"noise-value": {usage: "noise-value <0-254>", summary: "Set ANC depth value", build: byteCommand("noise-value <0-254>", "noise value", 0, 254, (*quicky.Client).SetNoiseValue)},

	"volume":        {usage: "volume <level|left> [right]", summary: "Set volume (0-100; one value sets both ears)", build: volumeCommand},
	"tone-volume":   {usage: "tone-volume <0-100>", summary: "Set tone/notification volume", build: byteCommand("tone-volume <0-100>", "tone volume", 0, 100, (*quicky.Client).SetToneVolume)},
	"latency":       {usage: "latency <on|off>", summary: "Set low latency mode", build: boolCommand("latency <on|off>", "low latency", (*quicky.Client).SetLowLatency)},
	"low-latency":   {usage: "low-latency <on|off>", summary: "Alias for latency", build: boolCommand("low-latency <on|off>", "low latency", (*quicky.Client).SetLowLatency)},
	"ldac":          {usage: "ldac <on|off>", summary: "Enable or disable LDAC", build: boolCommand("ldac <on|off>", "LDAC", (*quicky.Client).SetLDAC)},
	"adaptive-eq":   {usage: "adaptive-eq <on|off>", summary: "Enable or disable adaptive EQ", build: boolCommand("adaptive-eq <on|off>", "adaptive EQ", (*quicky.Client).SetAdaptiveEQ)},
	"spatial":       {usage: "spatial <on|off>", summary: "Enable or disable spatial audio", build: boolCommand("spatial <on|off>", "spatial audio", (*quicky.Client).SetSpatialAudio)},
	"focus":         {usage: "focus <on|off>", summary: "Enable or disable focus mode", build: boolCommand("focus <on|off>", "focus mode", (*quicky.Client).SetFocusMode)},
	"env":           {usage: "env <on|off|state>", summary: "Set environment adaptation", build: switchCommand("env <on|off|state>", "environment adaptation", (*quicky.Client).SetEnvAdaptation)},
	"music-mode":    {usage: "music-mode <0-255>", summary: "Set music mode", build: byteCommand("music-mode <0-255>", "music mode", 0, 255, (*quicky.Client).SetMusicMode)},
	"play-mode":     {usage: "play-mode <0-255>", summary: "Set play mode", build: byteCommand("play-mode <0-255>", "play mode", 0, 255, (*quicky.Client).SetPlayMode)},
	"balance":       {usage: "balance <0-100>", summary: "Set sound balance (0 left, 50 center, 100 right)", build: byteCommand("balance <0-100>", "sound balance", 0, 100, (*quicky.Client).SetSoundBalance)},
	"tws":           {usage: "tws <on|off>", summary: "Enable or disable TWS", build: boolCommand("tws <on|off>", "TWS", (*quicky.Client).SetTWSEnable)},
	"music-control": {usage: "music-control <0-255>", summary: "Send a music control action", build: musicControlCommand},

	"in-ear":             {usage: "in-ear <on|off>", summary: "Enable or disable in-ear detection", build: boolCommand("in-ear <on|off>", "in-ear detection", (*quicky.Client).SetInEarDetection)},
	"in-ear-sensitivity": {usage: "in-ear-sensitivity <0-2>", summary: "Set in-ear detection sensitivity (0 low, 1 medium, 2 high)", build: byteCommand("in-ear-sensitivity <0-2>", "in-ear sensitivity", 0, 2, (*quicky.Client).SetInEarSensitivity)},
	"wearing":            {usage: "wearing <on|off> [musicIndex] [ancIndex]", summary: "Set wearing detection (indices default to 1)", build: wearingCommand},
	"wearing-v2":         {usage: "wearing-v2 <on|off> [musicIndex] [ancIndex] [tone]", summary: "Set wearing detection v2 with tone toggle", build: wearingV2Command},
	"earfit":             {usage: "earfit <start|stop>", summary: "Start or stop the ear-tip fit test", build: earfitCommand},

	"led":           {usage: "led <on|off>", summary: "Enable or disable the LED indicator switch", build: boolCommand("led <on|off>", "LED switch", (*quicky.Client).SetLEDSwitch)},
	"led-mode":      {usage: "led-mode <on|off>", summary: "Set LED mode", build: boolCommand("led-mode <on|off>", "LED mode", (*quicky.Client).SetLEDMode)},
	"led-effect":    {usage: "led-effect <speed> <brightness> <effect> <r,g,b>...", summary: "Set LED effect speed, brightness, effect and colors", build: ledEffectCommand},
	"light-flash":   {usage: "light-flash <on|off>", summary: "Find earphone / light flash", build: boolCommand("light-flash <on|off>", "light flash", (*quicky.Client).SetLightFlash)},
	"sleep":         {usage: "sleep <on|off>", summary: "Enable or disable sleep mode", build: boolCommand("sleep <on|off>", "sleep mode", (*quicky.Client).SetSleepMode)},
	"standby":       {usage: "standby <0-255>", summary: "Set standby state", build: byteCommand("standby <0-255>", "standby state", 0, 255, (*quicky.Client).SetStandby)},
	"auto-off":      {usage: "auto-off <0-65535>", summary: "Set auto power-off time in minutes", build: autoOffCommand},
	"power-manager": {usage: "power-manager <reserveTime> <currentTime>", summary: "Set auto power-off reserve and current time", build: powerManagerCommand},

	"eq-read":      {usage: "eq-read [v1|v2]", summary: "Read the parametric EQ (v2 = 0x22, v1 = 0x20)", build: eqReadCommand},
	"eq-set":       {usage: "eq-set <index> <masterGain> <freq:gain:q[:type]> ...", summary: "Set parametric EQ v2 (max 20 bands)", build: eqSetCommand((*quicky.Client).SetEQV2, "eq-set <index> <masterGain> <freq:gain:q[:type]> ...")},
	"eq-preset":    {usage: "eq-preset <index> <masterGain> <gain1..gain10>", summary: "Set a 10-band parametric preset via EQ v1", build: eqPresetCommand},
	"eq-left":      {usage: "eq-left <index> <masterGain> <freq:gain:q[:type]> ...", summary: "Set left-channel parametric EQ", build: eqSetCommand((*quicky.Client).SetEQLeft, "eq-left <index> <masterGain> <freq:gain:q[:type]> ...")},
	"eq-right":     {usage: "eq-right <index> <masterGain> <freq:gain:q[:type]> ...", summary: "Set right-channel parametric EQ", build: eqSetCommand((*quicky.Client).SetEQRight, "eq-right <index> <masterGain> <freq:gain:q[:type]> ...")},
	"eq-direct":    {usage: "eq-direct <type> <hex bytes>", summary: "Write raw bytes to the EQ characteristic", build: eqDirectCommand},
	"max-eq-count": {usage: "max-eq-count", summary: "Read the device's custom EQ band limit", build: maxEQCountCommand},

	"key-read":       {usage: "key-read", summary: "Read key mappings (requests 0x2B)", build: keyReadCommand},
	"key-set":        {usage: "key-set <key:func> ...", summary: "Write key mappings (names or numeric ids)", build: keySetCommand},
	"sync-time":      {usage: "sync-time", summary: "Synchronize the device clock to the current time", build: syncTimeCommand},
	"alarm-add":      {usage: "alarm-add <id> <hour> <minute> <cycle>", summary: "Add an alarm", build: alarmAddCommand},
	"alarm-delete":   {usage: "alarm-delete <id>", summary: "Delete an alarm", build: alarmDeleteCommand},
	"alarm-edit":     {usage: "alarm-edit <id> <on|off> <hour> <minute> <cycle> <index>", summary: "Edit an alarm", build: alarmEditCommand},
	"ai":             {usage: "ai <0-255>", summary: "Trigger an AI action", build: byteCommand("ai <0-255>", "AI action", 0, 255, (*quicky.Client).TriggerAI)},
	"custom-eq-test": {usage: "custom-eq-test <on|off|state>", summary: "Set custom EQ test state", build: switchCommand("custom-eq-test <on|off|state>", "custom EQ test", (*quicky.Client).SetCustomEQTest)},
	"game-config":    {usage: "game-config <0-255>", summary: "Set game mode configuration", build: byteCommand("game-config <0-255>", "game config", 0, 255, (*quicky.Client).SetGameConfig)},
	"tone":           {usage: "tone <0-255>", summary: "Play a tone by id", build: byteCommand("tone <0-255>", "tone", 0, 255, (*quicky.Client).PlayTone)},
	"take-photo":     {usage: "take-photo <0-255>", summary: "Send a remote shutter action", build: byteCommand("take-photo <0-255>", "take-photo action", 0, 255, (*quicky.Client).TakePhoto)},
	"test-mode":      {usage: "test-mode <on|off>", summary: "Enable or disable test mode", build: boolCommand("test-mode <on|off>", "test mode", (*quicky.Client).SetTestMode)},
	"audio-language": {usage: "audio-language <language>", summary: "Set the voice prompt language", build: audioLanguageCommand},

	"music-status": {usage: "music-status <id> <playing|paused> [playMode]", summary: "Report music playback status", build: musicStatusCommand},
	"music-info":   {usage: "music-info <startToneId> <musicId>:<total>...", summary: "Set music library file metadata", build: musicInfoCommand},

	"req":           {usage: "req <cmdId>", summary: "Send a RequestData (0xFE) command", build: reqCommand},
	"listen":        {usage: "listen [--timeout <duration>]", summary: "Stream device events until Ctrl-C or timeout", build: listenCommand},
	"raw":           {usage: "raw <hex bytes>", summary: "Send a raw command (first byte is cmdId, rest are params)", build: rawCommand},
	"read-state":    {usage: "read-state", summary: "Read state characteristic 0x000F", build: readHexCommand("read-state", "State", (*quicky.Client).ReadState)},
	"read-settings": {usage: "read-settings", summary: "Read settings characteristic 0x000E", build: readHexCommand("read-settings", "Settings", (*quicky.Client).ReadSettings)},
	"read-eq-raw":   {usage: "read-eq-raw", summary: "Read EQ characteristic 0x000B", build: readHexCommand("read-eq-raw", "EQ raw", (*quicky.Client).ReadEQRaw)},
	"read-key-raw":  {usage: "read-key-raw", summary: "Read key-function characteristic 0x000D", build: readHexCommand("read-key-raw", "Key function raw", (*quicky.Client).ReadKeyFunctionRaw)},

	"rename":        {usage: "rename <name>", summary: "Rename the device", build: renameCommand},
	"reset":         {usage: "reset", summary: "Reset to default settings", build: noArgCommand("reset", "Command sent: Reset to default", (*quicky.Client).ResetDefault)},
	"pairing-clear": {usage: "pairing-clear", summary: "Clear pairing information", build: noArgCommand("pairing-clear", "Command sent: Clear pairing", (*quicky.Client).ClearPairing)},
	"factory-reset": {usage: "factory-reset", summary: "Perform a factory reset", build: noArgCommand("factory-reset", "Command sent: Factory reset", (*quicky.Client).FactoryReset)},
}
