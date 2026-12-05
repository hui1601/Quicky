package constant

import "tinygo.org/x/bluetooth"

func init() {
	ServiceUUID, _ = bluetooth.ParseUUID("0000a001-0000-1000-8000-00805f9b34fb")
	CommandUUID, _ = bluetooth.ParseUUID("00001001-0000-1000-8000-00805f9b34fb")
	NotifyUUID, _ = bluetooth.ParseUUID("00001002-0000-1000-8000-00805f9b34fb")
	EQUUID, _ = bluetooth.ParseUUID("0000000b-0000-1000-8000-00805f9b34fb")
	KeyFuncUUID, _ = bluetooth.ParseUUID("0000000d-0000-1000-8000-00805f9b34fb")
	BatteryUUID, _ = bluetooth.ParseUUID("00000008-0000-1000-8000-00805f9b34fb")
	VersionUUID, _ = bluetooth.ParseUUID("00000007-0000-1000-8000-00805f9b34fb")
	SettingsUUID, _ = bluetooth.ParseUUID("0000000e-0000-1000-8000-00805f9b34fb")
	StateReadUUID, _ = bluetooth.ParseUUID("0000000f-0000-1000-8000-00805f9b34fb")
	CCCDUUID, _ = bluetooth.ParseUUID("00002902-0000-1000-8000-00805f9b34fb")

	// JL (Jieli) RCSP protocol UUIDs
	JLServiceUUID, _ = bluetooth.ParseUUID("0000a002-0000-1000-8000-00805f9b34fb")
	JLCommandUUID, _ = bluetooth.ParseUUID("00000001-0000-1000-8000-00805f9b34fb")
	JLNotifyUUID, _ = bluetooth.ParseUUID("00000002-0000-1000-8000-00805f9b34fb")

	// Wuqi (SoundProtocol3936) UUIDs
	WuqiServiceUUID, _ = bluetooth.ParseUUID("00007033-0000-1000-8000-00805f9b34fb")
	WuqiCommandUUID, _ = bluetooth.ParseUUID("00002001-0000-1000-8000-00805f9b34fb")
	WuqiNotifyUUID, _ = bluetooth.ParseUUID("00002002-0000-1000-8000-00805f9b34fb")
}

const (
	// QCYCompanyID is the BLE manufacturer data company ID for QCY devices.
	QCYCompanyID uint16 = 0x521c
)

var (
	// Standard QCY protocol UUIDs
	ServiceUUID   bluetooth.UUID
	CommandUUID   bluetooth.UUID
	NotifyUUID    bluetooth.UUID
	EQUUID        bluetooth.UUID
	KeyFuncUUID   bluetooth.UUID
	BatteryUUID   bluetooth.UUID
	VersionUUID   bluetooth.UUID
	SettingsUUID  bluetooth.UUID // 0x000E — ZR settings / time-sync characteristic
	StateReadUUID bluetooth.UUID // 0x000F — bulk state snapshot
	CCCDUUID      bluetooth.UUID

	// JL (Jieli) RCSP protocol UUIDs
	JLServiceUUID bluetooth.UUID // 0xA002
	JLCommandUUID bluetooth.UUID // 0x0001
	JLNotifyUUID  bluetooth.UUID // 0x0002

	// Wuqi (SoundProtocol3936) UUIDs
	WuqiServiceUUID bluetooth.UUID // 0x7033
	WuqiCommandUUID bluetooth.UUID // 0x2001
	WuqiNotifyUUID  bluetooth.UUID // 0x2002
)
