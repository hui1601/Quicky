package quicky

import (
	"errors"
	"image/color"

	"github.com/hui1601/Quicky/internal/command"
)

func (c *Client) ResetDefault() error {
	return c.send(command.NewResetDefaultCommand())
}

func (c *Client) ClearPairing() error {
	return c.send(command.NewResetPairCommand())
}

func (c *Client) FactoryReset() error {
	return c.send(command.NewFactoryResetCommand())
}

type MusicAction = command.MusicControlAction

func (c *Client) MusicControl(action MusicAction) error {
	return c.send(command.NewMusicControlCommand(action))
}

func (c *Client) SetLightFlash(on bool) error {
	return c.send(command.NewLightFlashCommand(on))
}

func (c *Client) SetInEarDetection(on bool) error {
	return c.send(command.NewInEarTestCommand(on))
}

func (c *Client) SetNoiseValue(value byte) error {
	return c.send(command.NewNoiseValueCommand(value))
}

type NoiseCancelMode = command.NoiseCancelMode

const (
	NoiseCancelOff          = command.NoiseCancelOff
	NoiseCancelANC          = command.NoiseCancelANC
	NoiseCancelOutdoor      = command.NoiseCancelOutdoor
	NoiseCancelTransparency = command.NoiseCancelTransparency
)

func (c *Client) SetNoiseCancelMode(mode NoiseCancelMode) error {
	return c.send(command.NewNoiseCancelModeCommand(mode))
}

// SetANCPacked routes a packed ANC selection exactly like the app: values up
// to 0xFF are simple 0x0C modes; larger values are 0x17 mode/subScene/noise.
// Packed 0x030100 is the app's special case [0x03, 0x02, 0x00].
func (c *Client) SetANCPacked(packed int) error {
	if packed < 0 || packed > 0xFFFFFF {
		return errors.New("quicky: ANC packed value out of range")
	}
	if packed <= 0xFF {
		return c.SetNoiseCancelMode(NoiseCancelMode(packed))
	}
	if packed == 0x030100 {
		return c.SetANCSetting(0x03, 0x02, 0x00)
	}
	return c.SetANCSetting(byte(packed>>16), byte(packed>>8), byte(packed))
}

// SetSettingValue drives a product-declared toggle by command ID.
func (c *Client) SetSettingValue(cmdID byte, enabled bool) error {
	return c.send(command.NewSettingValueCommand(cmdID, enabled))
}

// SetVocalBoost enables voice enhancement and falls back to transparency
// level 1 when disabled, because 0x17 has no pure "off" state.
func (c *Client) SetVocalBoost(enabled bool) error {
	if enabled {
		return c.SetANCSetting(0x0E, 0x01, 0x00)
	}
	return c.SetANCSetting(0x0A, 0x01, 0x00)
}

func (c *Client) SetANCSetting(mode, subScene, noiseValue byte) error {
	return c.send(command.NewANCSettingCommand(mode, subScene, noiseValue))
}

func (c *Client) SetVolume(left, right byte) error {
	return c.send(command.NewVolumeCommand(left, right))
}

func (c *Client) SetLowLatency(on bool) error {
	return c.send(command.NewLowLatencyCommand(on))
}

func (c *Client) SetMonitoring(value byte) error {
	return c.send(command.NewMonitoringCommand(value))
}

func (c *Client) SetTestMode(on bool) error {
	return c.send(command.NewTestModeCommand(on))
}

func (c *Client) SetSleepMode(on bool) error {
	return c.send(command.NewSleepModeCommand(on))
}

func (c *Client) StartEarTipFitTest() error {
	return c.send(command.NewEarTipFitStartCommand())
}

func (c *Client) StopEarTipFitTest() error {
	return c.send(command.NewEarTipFitStopCommand())
}

func (c *Client) SetLEDMode(on bool) error {
	return c.send(command.NewLEDModeCommand(on))
}

// SetPowerManager keeps the original two-value form; SetAutoOffTime is the
// app-equivalent single-value write.
func (c *Client) SetPowerManager(reserveTime, currentTime int32) error {
	return c.send(command.NewBookingRebootCommand(reserveTime, currentTime))
}

func (c *Client) SetAutoOffTime(minutes int) error {
	if minutes < 0 {
		return errors.New("quicky: negative auto-off time")
	}
	return c.send(command.NewPowerManagerCommand(uint16(minutes)))
}

func (c *Client) SetSoundBalance(value byte) error {
	return c.send(command.NewSoundBalanceCommand(int32(value)))
}

func (c *Client) SetName(name string) error {
	return c.send(command.NewChangeNameCommand(name))
}

func (c *Client) SetAudioLanguage(lang string) error {
	return c.send(command.NewAudioLangCommand(lang))
}

func (c *Client) SetToneVolume(volume byte) error {
	return c.send(command.NewToneVolumeCommand(volume))
}

func (c *Client) TakePhoto(action byte) error {
	return c.send(command.NewTakePhotoCommand(action))
}

func (c *Client) SetStandby(state byte) error {
	return c.send(command.NewStandbyCommand(state))
}

func (c *Client) SetLDAC(on bool) error {
	return c.send(command.NewLDACCommand(on))
}

func (c *Client) SetAdaptiveEQ(on bool) error {
	return c.send(command.NewAdaptiveEQCommand(on))
}

func (c *Client) SetWearingDetection(enable bool, musicIndex, ancIndex byte) error {
	return c.send(command.NewWearingDetectionCommand(enable, musicIndex, ancIndex))
}

func (c *Client) SetWearingDetectionV2(enable bool, musicIndex, ancIndex byte, toneEnable bool) error {
	return c.send(command.NewWearingDetectionV2Command(enable, musicIndex, ancIndex, toneEnable))
}

func (c *Client) SetSpatialAudio(on bool) error {
	return c.send(command.NewSpatialAudioCommand(on))
}

func (c *Client) SetMusicMode(mode byte) error {
	return c.send(command.NewMusicModeCommand(mode))
}

func (c *Client) SetEnvAdaptation(state byte) error {
	return c.send(command.NewEnvAdaptationCommand(state))
}

func (c *Client) SetTWSEnable(on bool) error {
	return c.send(command.NewTWSEnableCommand(on))
}

func (c *Client) SetLEDSwitch(on bool) error {
	return c.send(command.NewLEDSwitchCommand(on))
}

func (c *Client) SetLEDEffect(speed, brightness, effectIndex byte, colors []color.RGBA) error {
	return c.send(command.NewLEDEffectCommand(speed, brightness, effectIndex, colors))
}

func (c *Client) SetPlayMode(mode byte) error {
	return c.send(command.NewPlayModeCommand(mode))
}

func (c *Client) SetFocusMode(on bool) error {
	return c.send(command.NewFocusModeCommand(on))
}

func (c *Client) SetMusicStatus(musicID uint32, isPlaying bool, playMode byte) error {
	return c.send(command.NewMusicStatusCommand(musicID, isPlaying, playMode))
}

type MusicFile struct {
	MusicID uint32
	Total   uint16
}

func (c *Client) SetMusicInfo(startToneID byte, files []MusicFile) error {
	internal := make([]command.MusicFile, len(files))
	for i, f := range files {
		internal[i] = command.MusicFile{MusicID: f.MusicID, Total: f.Total}
	}
	return c.send(command.NewMusicInfoCommand(startToneID, internal))
}

func (c *Client) PlayTone(toneID byte) error {
	return c.send(command.NewTonePlayCommand(toneID))
}

func (c *Client) AddAlarm(alarmID, hour, minute, cycle byte) error {
	return c.send(command.NewAlarmAddCommand(alarmID, hour, minute, cycle))
}

func (c *Client) DeleteAlarm(alarmID byte) error {
	return c.send(command.NewAlarmDeleteCommand(alarmID))
}

func (c *Client) EditAlarm(alarmID byte, enable bool, hour, minute, cycle, index byte) error {
	return c.send(command.NewAlarmEditCommand(alarmID, enable, hour, minute, cycle, index))
}

func (c *Client) TriggerAI(action byte) error {
	return c.send(command.NewAICommand(action))
}

func (c *Client) SetCustomEQTest(state byte) error {
	return c.send(command.NewCustomEQTestCommand(state))
}

func (c *Client) SetInEarSensitivity(level byte) error {
	return c.send(command.NewInEarSensitivityCommand(level))
}

func (c *Client) SetGameConfig(config byte) error {
	return c.send(command.NewGameConfigCommand(config))
}

func (c *Client) RequestData(cmdID byte) error {
	return c.send(command.NewRequestDataCommand(cmdID))
}
