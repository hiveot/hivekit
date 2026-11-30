// Package vocab with HiveOT action names
package vocab

// type: ActionClasses
// namespace: hiveot
const (
	ActionDimmer          = "hiveot:dimmer"
	ActionDimmerDecrement = "hiveot:dimmer:decrement"
	ActionDimmerIncrement = "hiveot:dimmer:increment"
	ActionDimmerSet       = "hiveot:dimmer:set"
	ActionMedia           = "hiveot:media"
	ActionMediaNext       = "hiveot:media:next"
	ActionMediaPause      = "hiveot:media:pause"
	ActionMediaPlay       = "hiveot:media:play"
	ActionMediaPrevious   = "hiveot:media:previous"
	ActionMediaStop       = "hiveot:media:stop"
	ActionVolumeMute      = "hiveot:volume:mute"
	ActionVolumeUnmute    = "hiveot:volume:unmute"
	ActionVolumeSet       = "hiveot:volume:set"
	ActionVolumeDecrease  = "hiveot:volume:decrease"
	ActionVolumeIncrease  = "hiveot:volume:increase"
	ActionSwitchOn        = "hiveot:switch:on"
	ActionSwitchOff       = "hiveot:switch:off"
	ActionSwitchSet       = "hiveot:switch:set"
	ActionSwitchToggle    = "hiveot:switch:toggle"
	ActionThingDisable    = "hiveot:thing:disable"
	ActionThingEnable     = "hiveot:thing:enable"
	ActionThingStart      = "hiveot:thing:start"
	ActionThingStop       = "hiveot:thing:stop"
	ActionValveClose      = "hiveot:valve:close"
	ActionValveOpen       = "hiveot:valve:open"
)

// end of ActionClasses

// ActionClassesMap maps @type to symbol, title and description
var ActionClassesMap = map[string]struct {
	Symbol      string
	Title       string
	Description string
}{
	ActionDimmer:          {Symbol: "", Title: "Dimmer", Description: "General dimmer action"},
	ActionDimmerDecrement: {Symbol: "", Title: "Lower dimmer", Description: ""},
	ActionDimmerIncrement: {Symbol: "", Title: "Increase dimmer", Description: ""},
	ActionDimmerSet:       {Symbol: "", Title: "Set dimmer", Description: "Action to set the dimmer value"},

	ActionMedia:         {Symbol: "", Title: "Media control", Description: "Commands to control media recording and playback"},
	ActionMediaNext:     {Symbol: "", Title: "Next", Description: "Next track or station"},
	ActionMediaPause:    {Symbol: "", Title: "Pause", Description: "Pause playback"},
	ActionMediaPlay:     {Symbol: "", Title: "Play", Description: "Start or continue playback"},
	ActionMediaPrevious: {Symbol: "", Title: "Previous", Description: "Previous track or station"},
	ActionMediaStop:     {Symbol: "", Title: "Stop", Description: "Stop playback"},

	ActionThingDisable:   {Symbol: "", Title: "Disable", Description: "Action to disable a thing"},
	ActionThingEnable:    {Symbol: "", Title: "Enable", Description: "Action to enable a thing"},
	ActionThingStop:      {Symbol: "", Title: "Stop", Description: "Stop a running task"},
	ActionThingStart:     {Symbol: "", Title: "Start", Description: "Start running a task"},
	ActionValveClose:     {Symbol: "", Title: "Close valve", Description: "Action to close the valve"},
	ActionValveOpen:      {Symbol: "", Title: "Open valve", Description: "Action to open the valve"},
	ActionSwitchOn:       {Symbol: "", Title: "On", Description: "Action to set the switch on state"},
	ActionSwitchOff:      {Symbol: "", Title: "Off", Description: "Action to set the switch off state"},
	ActionSwitchSet:      {Symbol: "", Title: "Set On/Off", Description: "Action to set the switch on/off state"},
	ActionSwitchToggle:   {Symbol: "", Title: "Toggle switch", Description: "Action to toggle the switch"},
	ActionVolumeDecrease: {Symbol: "", Title: "Decrease volume", Description: "Decrease volume"},
	ActionVolumeMute:     {Symbol: "", Title: "Mute", Description: "Mute audio"},
	ActionVolumeSet:      {Symbol: "", Title: "Volume", Description: "Set volume level"},
	ActionVolumeUnmute:   {Symbol: "", Title: "Unmute", Description: "Unmute audio"},
	ActionVolumeIncrease: {Symbol: "", Title: "Increase volume", Description: "Increase volume"},
}
