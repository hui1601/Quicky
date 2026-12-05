package command

// ANCScene defines advanced ANC scene modes used by command 0x17.
// These map to the custom ANC scenes supported by some QCY earbuds.
type ANCScene byte

const (
	ANCSceneOff              ANCScene = 0x00
	ANCSceneSilentEnv        ANCScene = 0x02 // Levels 1-3 via SubScene
	ANCSceneWorkingEnv       ANCScene = 0x03 // Levels 1-3 via SubScene
	ANCSceneNoisyEnv         ANCScene = 0x04 // Levels 1-3 via SubScene
	ANCSceneTransparency     ANCScene = 0x0A // Levels 1-7 via SubScene
	ANCSceneOutdoor          ANCScene = 0x0B // Some models
	ANCSceneAdaptive         ANCScene = 0x0C // Some models
	ANCSceneWindDrying       ANCScene = 0x0D // Some models
	ANCSceneVoiceEnhancement ANCScene = 0x0E // Some models
)

// NewANCSettingCommand creates an advanced ANC setting command (opcode 0x17).
//
// Parameters:
//   - mode:       ANC scene mode (see ANCScene constants)
//   - subScene:   Level within the scene (1-3 for ANC scenes, 1-7 for transparency)
//   - noiseValue: Noise cancellation depth value (0-254), or 0xFF to read current value
//
// The QCY app uses this command instead of 0x0C when earbuds support custom ANC,
// because 0x0C only accepts a single raw mode byte and is ignored by models
// that expect the 3-byte 0x17 payload.
//
// Common combinations:
//   - Off:                    mode=0x00, subScene=0x00, noiseValue=0x00
//   - Silent Environment L1:  mode=0x02, subScene=0x01, noiseValue=0x00
//   - Silent Environment L2:  mode=0x02, subScene=0x02, noiseValue=0x00
//   - Silent Environment L3:  mode=0x02, subScene=0x03, noiseValue=0x00
//   - Working Environment L1: mode=0x03, subScene=0x01, noiseValue=0x00
//   - Working Environment L2: mode=0x03, subScene=0x02, noiseValue=0x00
//   - Working Environment L3: mode=0x03, subScene=0x03, noiseValue=0x00
//   - Noisy Environment L1:   mode=0x04, subScene=0x01, noiseValue=0x00
//   - Noisy Environment L2:   mode=0x04, subScene=0x02, noiseValue=0x00
//   - Noisy Environment L3:   mode=0x04, subScene=0x03, noiseValue=0x00
//   - Transparency L1:        mode=0x0A, subScene=0x01, noiseValue=0x00
//   - Transparency L7:        mode=0x0A, subScene=0x07, noiseValue=0x00
func NewANCSettingCommand(mode, subScene, noiseValue byte) *Command {
	return NewCommand(0x17, []byte{mode, subScene, noiseValue})
}
