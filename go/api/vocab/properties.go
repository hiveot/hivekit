// Package vocab with HiveOT and WoT vocabulary names for TD Things, properties, events and actions
package vocab

// type: PropertyClasses
// namespace: hiveot
const (
	PropAlarmMotion           = "hiveot:alarm:motion"
	PropAlarmStatus           = "hiveot:alarm:status"
	PropDevice                = "hiveot:device"
	PropDeviceBattery         = "hiveot:device:battery"
	PropDeviceDescription     = "hiveot:device:description"
	PropDeviceEnabledDisabled = "hiveot:device:enabled-disabled"
	PropDeviceFirmwareVersion = "hiveot:device:firmwareversion"
	PropDeviceHardwareVersion = "hiveot:device:hardwareversion"
	PropDeviceMake            = "hiveot:device:make"
	PropDeviceModel           = "hiveot:device:model"
	PropDevicePollinterval    = "hiveot:device:pollinterval"
	PropDeviceSoftwareVersion = "hiveot:device:softwareversion"
	PropDeviceStatus          = "hiveot:device:status"
	PropDeviceTime            = "hiveot:env:time"
	PropDeviceTimezone        = "hiveot:env:timezone"
	PropDeviceTitle           = "hiveot:device:title"

	PropElectric             = "hiveot:electric"
	PropElectricCurrent      = "hiveot:electric:current"
	PropElectricEnergy       = "hiveot:electric:energy"
	PropElectricOverload     = "hiveot:electric:overload"
	PropElectricPower        = "hiveot:electric:poer"
	PropElectricVoltage      = "hiveot:electric:voltage"
	PropEnv                  = "hiveot:env"
	PropEnvAcceleration      = "hiveot:env:acceleration"
	PropEnvAirquality        = "hiveot:env:airquality"
	PropEnvCO                = "hiveot:env:co"
	PropEnvCO2               = "hiveot:env:co2"
	PropEnvCpuload           = "hiveot:env:cpuload"
	PropEnvDewpoint          = "hiveot:env:dewpoint"
	PropEnvFuelFlowrate      = "hiveot:env:fuel:flowrate"
	PropEnvFuelLevel         = "hiveot:env:fuel:level"
	PropEnvHumidex           = "hiveot:env:humidex"
	PropEnvHumidity          = "hiveot:env:humidity"
	PropEnvLuminance         = "hiveot:env:luminance"
	PropEnvPrecipitation     = "hiveot:env:precipitation"
	PropEnvPrecipitationRain = "hiveot:env:precipitation:rain"
	PropEnvPrecipitationSnow = "hiveot:env:precipitation:snow"
	PropEnvPressure          = "hiveot:env:pressure"
	PropEnvPressureSeaLevel  = "hiveot:env:barometer:msl"
	PropEnvPressureSurface   = "hiveot:env:barometer:surface"
	PropEnvTemperature       = "hiveot:env:temperature"
	PropEnvUV                = "hiveot:env:uv"
	PropEnvVibration         = "hiveot:env:vibration"
	PropEnvVolume            = "hiveot:env:volume"
	PropEnvWaterFlowrate     = "hiveot:env:water:flowrate"
	PropEnvWaterLevel        = "hiveot:env:water:level"
	PropEnvWindGusts         = "hiveot:env:wind:gusts"
	PropEnvWindHeading       = "hiveot:env:wind:heading"
	PropEnvWindSpeed         = "hiveot:env:wind:speed"
	PropLocation             = "hiveot:location"
	PropLocationCity         = "hiveot:location:city"
	PropLocationLatitude     = "hiveot:location:latitude"
	PropLocationLongitude    = "hiveot:location:longitude"
	PropLocationName         = "hiveot:location:name"
	PropLocationStreet       = "hiveot:location:street"
	PropLocationZipcode      = "hiveot:location:zipcode"
	PropMedia                = "hiveot:media"
	PropMediaMuted           = "hiveot:media:muted"
	PropMediaPaused          = "hiveot:media:paused"
	PropMediaPlaying         = "hiveot:media:playing"
	PropMediaStation         = "hiveot:media:station"
	PropMediaTrack           = "hiveot:media:track"
	PropMediaVolume          = "hiveot:media:volume"
	PropNet                  = "hiveot:net"
	PropNetAddress           = "hiveot:net:address"
	PropNetConnection        = "hiveot:net:connection"
	PropNetDomainname        = "hiveot:net:domainname"
	PropNetGateway           = "hiveot:net:gateway"
	PropNetHostname          = "hiveot:net:hostname"
	PropNetIP4               = "hiveot:net:ip4"
	PropNetIP6               = "hiveot:net:ip6"
	PropNetLatency           = "hiveot:net:latency"
	PropNetMAC               = "hiveot:net:mac"
	PropNetMask              = "hiveot:net:mask"
	PropNetPort              = "hiveot:net:port"
	PropNetSignalstrength    = "hiveot:net:signalstrength"
	PropNetSubnet            = "hiveot:net:subnet"
	PropStatusOnOff          = "hiveot:status:onoff"
	PropStatusOpenClosed     = "hiveot:status:openclosed"
	PropStatusStartedStopped = "hiveot:status:started-stopped"
	PropStatusYesNo          = "hiveot:status:yes-no"
	PropSwitch               = "hiveot:switch"
	PropSwitchDimmer         = "hiveot:switch:dimmer"
	PropSwitchLight          = "hiveot:switch:light"
	PropSwitchLocked         = "hiveot:switch:locked"
	PropSwitchOnOff          = "hiveot:switch:onoff"
)

// end of PropertyClasses

// TODO: change this to a json or yaml table
// PropertyClassesMap maps @type to symbol, title and description
var PropertyClassesMap = map[string]struct {
	Symbol      string
	Title       string
	Description string
}{
	PropAlarmMotion:           {Symbol: "", Title: "Motion", Description: "Motion detected"},
	PropDevice:                {Symbol: "", Title: "Device attributes", Description: "Attributes describing a device"},
	PropDeviceBattery:         {Symbol: "", Title: "Battery level", Description: "Device battery level"},
	PropDeviceEnabledDisabled: {Symbol: "", Title: "Enabled/Disabled", Description: "Enabled or disabled state"},
	PropDeviceHardwareVersion: {Symbol: "", Title: "Hardware version", Description: ""},
	PropDeviceStatus:          {Symbol: "", Title: "Status", Description: "Device status; alive, awake, dead, sleeping"},
	PropDeviceSoftwareVersion: {Symbol: "", Title: "Software version", Description: ""},
	PropDeviceTime:            {Symbol: "", Title: "Time", Description: "Current device time"},
	PropDeviceTimezone:        {Symbol: "", Title: "Timezone", Description: ""},
	PropEnv:                   {Symbol: "", Title: "Environmental property", Description: "Property of environmental sensor"},
	PropEnvFuelFlowrate:       {Symbol: "", Title: "Fuel flow rate", Description: ""},
	PropEnvLuminance:          {Symbol: "", Title: "Luminance", Description: ""},
	PropEnvUV:                 {Symbol: "", Title: "UV", Description: ""},
	PropEnvWaterFlowrate:      {Symbol: "", Title: "Water flow rate", Description: ""},
	PropEnvWindGusts:          {Symbol: "", Title: "Wind gusts", Description: "Speed of wind gusts"},

	PropMedia:                 {Symbol: "", Title: "Media commands", Description: "Control of media equipment"},
	PropMediaVolume:           {Symbol: "", Title: "Volume", Description: "Media volume setting"},
	PropNetAddress:            {Symbol: "", Title: "Address", Description: "Network address"},
	PropNetMask:               {Symbol: "", Title: "Netmask", Description: "Network mask. Example: 255.255.255.0 or 24/8"},
	PropEnvCO2:                {Symbol: "", Title: "Carbon dioxide level", Description: "Carbon dioxide level"},
	PropNetPort:               {Symbol: "", Title: "Port", Description: "Network port"},
	PropNetLatency:            {Symbol: "", Title: "Network latency", Description: "Delay between hub and client"},
	PropElectric:              {Symbol: "", Title: "Electrical properties", Description: "General group of electrical properties"},
	PropLocationCity:          {Symbol: "", Title: "City", Description: "City name"},
	PropNetMAC:                {Symbol: "", Title: "MAC", Description: "Hardware MAC address"},
	PropNetSignalstrength:     {Symbol: "", Title: "Signal strength", Description: "Wireless signal strength"},
	PropNetDomainname:         {Symbol: "", Title: "Domain name", Description: "Domainname of the client"},
	PropNetIP4:                {Symbol: "", Title: "IP4 address", Description: "Device IP4 address"},
	PropEnvCO:                 {Symbol: "", Title: "Carbon monoxide level", Description: "Carbon monoxide level"},
	PropEnvPressure:           {Symbol: "", Title: "Pressure", Description: ""},
	PropDeviceMake:            {Symbol: "", Title: "Make", Description: "Device manufacturer"},
	PropEnvDewpoint:           {Symbol: "", Title: "Dew point", Description: "Dew point temperature"},
	PropEnvVibration:          {Symbol: "", Title: "Vibration", Description: ""},
	PropDeviceTitle:           {Symbol: "", Title: "Title", Description: "Device friendly title"},
	PropEnvPressureSurface:    {Symbol: "", Title: "Surface level pressure", Description: "Surface level atmospheric pressure"},
	PropLocationStreet:        {Symbol: "", Title: "Street", Description: "Street address"},
	PropNet:                   {Symbol: "", Title: "Network properties", Description: "General network properties"},
	PropEnvPrecipitationSnow:  {Symbol: "", Title: "Snow precipitation", Description: "Precipitation as snow"},
	PropEnvPressureSeaLevel:   {Symbol: "", Title: "Sea level pressure", Description: "Sea level equivalent atmospheric pressure"},
	PropMediaTrack:            {Symbol: "", Title: "Track", Description: "Selected A/V track"},
	PropDeviceFirmwareVersion: {Symbol: "", Title: "Firmware version", Description: ""},
	PropElectricEnergy:        {Symbol: "", Title: "Energy", Description: "Electrical energy consumed"},
	PropElectricOverload:      {Symbol: "", Title: "Overload protection", Description: "Cut load on overload"},
	PropEnvCpuload:            {Symbol: "", Title: "CPU load level", Description: "Device CPU load level"},
	PropLocationLongitude:     {Symbol: "", Title: "Longitude", Description: "Longitude geographic coordinate"},
	PropMediaStation:          {Symbol: "", Title: "Station", Description: "Selected radio station"},
	PropLocationName:          {Symbol: "", Title: "Location name", Description: "Name of the location"},
	PropElectricCurrent:       {Symbol: "", Title: "Current", Description: "Electrical current"},
	PropEnvHumidex:            {Symbol: "", Title: "Humidex", Description: ""},
	PropEnvPrecipitation:      {Symbol: "", Title: "Precipitation", Description: "Total precipitation of rain and snow"},
	PropMediaPlaying:          {Symbol: "", Title: "Playing", Description: "Media is playing"},
	PropMediaMuted:            {Symbol: "", Title: "Muted", Description: "Audio is muted"},
	PropNetGateway:            {Symbol: "", Title: "Gateway", Description: "Network gateway address"},
	PropElectricPower:         {Symbol: "", Title: "Power", Description: "Electrical power being consumed"},
	PropEnvAcceleration:       {Symbol: "", Title: "Acceleration", Description: ""},
	PropEnvPrecipitationRain:  {Symbol: "", Title: "Rain precipitation", Description: "Precipitation as rain"},
	PropEnvTemperature:        {Symbol: "", Title: "Temperature", Description: ""},
	PropEnvWaterLevel:         {Symbol: "", Title: "Water level", Description: ""},
	PropLocationZipcode:       {Symbol: "", Title: "Zip code", Description: "Location ZIP code"},
	PropNetHostname:           {Symbol: "", Title: "Hostname", Description: "Hostname of the client"},
	PropNetIP6:                {Symbol: "", Title: "IP6 address", Description: "Device IP6 address"},
	PropDevicePollinterval:    {Symbol: "", Title: "Polling interval", Description: "Interval to poll for updates"},
	PropElectricVoltage:       {Symbol: "", Title: "Voltage", Description: "Electrical voltage potential"},
	PropEnvAirquality:         {Symbol: "", Title: "Air quality", Description: "Air quality level"},
	PropNetConnection:         {Symbol: "", Title: "Connection", Description: "Connection status, connected, connecting, retrying, disconnected,..."},
	PropStatusYesNo:           {Symbol: "", Title: "Yes/No", Description: "Status with yes or no value"},

	PropSwitchLocked:         {Symbol: "", Title: "Lock", Description: "Electric lock status"},
	PropStatusStartedStopped: {Symbol: "", Title: "Started/Stopped", Description: "Started or stopped status"},
	PropSwitch:               {Symbol: "", Title: "Switch status", Description: ""},
	PropSwitchDimmer:         {Symbol: "", Title: "Dimmer value", Description: ""},
	PropStatusOnOff:          {Symbol: "", Title: "On/off status", Description: ""},
	PropSwitchOnOff:          {Symbol: "", Title: "On/Off switch", Description: ""},

	PropDeviceDescription: {Symbol: "", Title: "Description", Description: "Device product description"},
	PropEnvVolume:         {Symbol: "", Title: "Volume", Description: ""},
	PropEnvWindHeading:    {Symbol: "", Title: "Wind heading", Description: "Direction wind is heading"},
	PropEnvWindSpeed:      {Symbol: "", Title: "Wind speed", Description: "Average speed of wind"},
	PropLocationLatitude:  {Symbol: "", Title: "Latitude", Description: "Latitude geographic coordinate"},
	PropNetSubnet:         {Symbol: "", Title: "Subnet", Description: "Network subnet address. Example: 192.168.0.0"},
	PropSwitchLight:       {Symbol: "", Title: "Light switch", Description: ""},
	PropLocation:          {Symbol: "", Title: "Location", Description: "General location information"},
	PropMediaPaused:       {Symbol: "", Title: "Paused", Description: "Media is paused"},
	PropStatusOpenClosed:  {Symbol: "", Title: "Open/Closed status", Description: ""},
	PropAlarmStatus:       {Symbol: "", Title: "Alarm state", Description: "Current alarm status"},
	PropDeviceModel:       {Symbol: "", Title: "Model", Description: "Device model"},
	PropEnvFuelLevel:      {Symbol: "", Title: "Fuel level", Description: ""},
	PropEnvHumidity:       {Symbol: "", Title: "Humidity", Description: ""},
}
