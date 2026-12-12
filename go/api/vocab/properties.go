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

	PropElectric         = "hiveot:electric"
	PropElectricCurrent  = "hiveot:electric:current"
	PropElectricEnergy   = "hiveot:electric:energy"
	PropElectricOverload = "hiveot:electric:overload"
	PropElectricPower    = "hiveot:electric:poer"
	PropElectricVoltage  = "hiveot:electric:voltage"

	// environmental properties
	PropEnv                 = "hiveot:env"
	PropEnvAcceleration     = "hiveot:env:acceleration"
	PropEnvAirquality       = "hiveot:env:airquality"
	PropEnvCloudCover       = "hiveot:env:cloudcover"
	PropEnvCO               = "hiveot:env:co"
	PropEnvCO2              = "hiveot:env:co2"
	PropEnvCpuload          = "hiveot:env:cpuload"
	PropEnvDewpoint         = "hiveot:env:dewpoint"
	PropEnvFreezingLevel    = "hiveot:env:freezing:level"
	PropEnvHumidex          = "hiveot:env:humidex"
	PropEnvHumidity         = "hiveot:env:humidity"
	PropEnvLuminance        = "hiveot:env:luminance"
	PropEnvPrecipitation    = "hiveot:env:precipitation"
	PropEnvPressure         = "hiveot:env:pressure"
	PropEnvPressureSeaLevel = "hiveot:env:pressure:msl"
	PropEnvPressureSurface  = "hiveot:env:pressure:surface"
	PropEnvRain             = "hiveot:env:rain"
	PropEnvSnow             = "hiveot:env:snow"
	PropEnvShowers          = "hiveot:env:showers"
	PropEnvTemperature      = "hiveot:env:temperature"
	PropEnvTemperatureRoad  = "hvieot:env:temperature:road"
	PropEnvTemperatureSoil  = "hvieot:env:temperature:soil"
	PropEnvUV               = "hiveot:env:uv"
	PropEnvVibration        = "hiveot:env:vibration"
	PropEnvVisibility       = "hiveot:env:visibility"
	PropEnvVolume           = "hiveot:env:volume"
	PropEnvWaterFlowrate    = "hiveot:env:water:flowrate"
	PropEnvWaterLevel       = "hiveot:env:water:level"
	PropEnvWeatherCode      = "hiveot:env:wmo:code"
	PropEnvWeatherDescr     = "hiveot:env:wmo:description"
	PropEnvWindDirection    = "hiveot:env:wind:direction"
	PropEnvWindGusts        = "hiveot:env:wind:gusts"
	PropEnvWindHeading      = "hiveot:env:wind:heading"
	PropEnvWindSpeed        = "hiveot:env:wind:speed"

	PropFuelFlowrate = "hiveot:env:fuel:flowrate"
	PropFuelLevel    = "hiveot:env:fuel:level"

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
	PropAlarmMotion:           {Title: "Motion", Description: "Motion detected"},
	PropAlarmStatus:           {Title: "Alarm state", Description: "Current alarm status"},
	PropDevice:                {Title: "Device attributes", Description: "Attributes describing a device"},
	PropDeviceBattery:         {Title: "Battery level", Description: "Device battery level"},
	PropDeviceDescription:     {Title: "Description", Description: "Device product description"},
	PropDeviceEnabledDisabled: {Title: "Enabled/Disabled", Description: "Enabled or disabled state"},
	PropDeviceFirmwareVersion: {Title: "Firmware version", Description: ""},
	PropDeviceHardwareVersion: {Title: "Hardware version", Description: ""},
	PropDeviceMake:            {Title: "Make", Description: "Device manufacturer"},
	PropDeviceModel:           {Title: "Model", Description: "Device model"},
	PropDevicePollinterval:    {Title: "Polling interval", Description: "Interval to poll for updates"},
	PropDeviceSoftwareVersion: {Title: "Software version", Description: ""},
	PropDeviceStatus:          {Title: "Status", Description: "Device status; alive, awake, dead, sleeping"},
	PropDeviceTime:            {Title: "Time", Description: "Current device time"},
	PropDeviceTimezone:        {Title: "Timezone", Description: ""},
	PropDeviceTitle:           {Title: "Title", Description: "Device friendly title"},
	PropElectric:              {Title: "Electrical properties", Description: "General group of electrical properties"},
	PropElectricCurrent:       {Title: "Current", Description: "Electrical current"},
	PropElectricEnergy:        {Title: "Energy", Description: "Electrical energy consumed"},
	PropElectricOverload:      {Title: "Overload protection", Description: "Cut load on overload"},
	PropElectricPower:         {Title: "Power", Description: "Electrical power being consumed"},
	PropElectricVoltage:       {Title: "Voltage", Description: "Electrical voltage potential"},

	PropEnv:                 {Title: "Environmental property", Description: "Property of environmental sensor"},
	PropEnvAcceleration:     {Title: "Acceleration", Description: ""},
	PropEnvAirquality:       {Title: "Air quality", Description: "Air quality level"},
	PropEnvCloudCover:       {Title: "Cloud cover", Description: " Percentage (0–100%) of the sky covered by clouds overall"},
	PropEnvCO:               {Title: "Carbon monoxide level", Description: "Carbon monoxide level"},
	PropEnvCO2:              {Title: "Carbon dioxide level", Description: "Carbon dioxide level"},
	PropEnvCpuload:          {Title: "CPU load level", Description: "Device CPU load level"},
	PropEnvDewpoint:         {Title: "Dew point", Description: "Temperature the air must cool to reach 100% saturation and form dew or frost"},
	PropEnvFreezingLevel:    {Title: "Freezing Level", Description: "Altitude above sea level (in meters) where the air temperature reaches 0°"},
	PropEnvHumidex:          {Title: "Humidex", Description: ""},
	PropEnvHumidity:         {Title: "Humidity", Description: "Percentage of moisture in the air"},
	PropEnvLuminance:        {Title: "Luminance", Description: ""},
	PropEnvPrecipitation:    {Title: "Precipitation", Description: "Total liquid water equivalent combining rain and snow"},
	PropEnvPressure:         {Title: "Pressure", Description: ""},
	PropEnvPressureSeaLevel: {Title: "Sea level pressure", Description: "Sea level equivalent atmospheric pressure"},
	PropEnvPressureSurface:  {Title: "Surface level pressure", Description: "Surface level atmospheric pressure"},
	PropEnvRain:             {Title: "Rain precipitation", Description: "Precipitation as rain"},
	PropEnvShowers:          {Title: "Showers", Description: "Rainfall from localized, short-lived cloud cells"},
	PropEnvSnow:             {Title: "Snow precipitation", Description: "Precipitation as snow"},
	PropEnvTemperature:      {Title: "Temperature", Description: ""},
	PropEnvTemperatureRoad:  {Title: "Road temperature", Description: ""},
	PropEnvTemperatureSoil:  {Title: "Soil temperature", Description: "Ground temperature at specific subsurface depth"},
	PropEnvUV:               {Title: "UV", Description: ""},
	PropEnvVibration:        {Title: "Vibration", Description: ""},
	PropEnvVisibility:       {Title: "Visibility", Description: "Horizontal viewing distance, reduced by fog, low clouds, precipitation, or aerosols."},
	PropEnvVolume:           {Title: "Volume", Description: ""},
	PropEnvWaterFlowrate:    {Title: "Water flow rate", Description: ""},
	PropEnvWaterLevel:       {Title: "Water level", Description: ""},
	PropEnvWeatherCode:      {Title: "Weather code", Description: "Numeric World Meteorological Organization (WMO) code (0–99)"},
	PropEnvWeatherDescr:     {Title: "Weather description", Description: "WMO description for weather code"},
	PropEnvWindDirection:    {Title: "Wind direction", Description: "Direction wind is coming from"},
	PropEnvWindGusts:        {Title: "Wind gusts", Description: "Speed of wind gusts"},
	PropEnvWindHeading:      {Title: "Wind heading", Description: "Direction wind is heading"},
	PropEnvWindSpeed:        {Title: "Wind speed", Description: "Average speed of wind"},

	PropFuelFlowrate: {Title: "Fuel flow rate", Description: ""},
	PropFuelLevel:    {Title: "Fuel level", Description: ""},

	PropLocation:             {Title: "Location", Description: "General location information"},
	PropLocationCity:         {Title: "City", Description: "City name"},
	PropLocationLatitude:     {Title: "Latitude", Description: "Latitude geographic coordinate"},
	PropLocationLongitude:    {Title: "Longitude", Description: "Longitude geographic coordinate"},
	PropLocationName:         {Title: "Location name", Description: "Name of the location"},
	PropLocationStreet:       {Title: "Street", Description: "Street address"},
	PropLocationZipcode:      {Title: "Zip code", Description: "Location ZIP code"},
	PropMedia:                {Title: "Media commands", Description: "Control of media equipment"},
	PropMediaMuted:           {Title: "Muted", Description: "Audio is muted"},
	PropMediaPaused:          {Title: "Paused", Description: "Media is paused"},
	PropMediaPlaying:         {Title: "Playing", Description: "Media is playing"},
	PropMediaStation:         {Title: "Station", Description: "Selected radio station"},
	PropMediaTrack:           {Title: "Track", Description: "Selected A/V track"},
	PropMediaVolume:          {Title: "Volume", Description: "Media volume setting"},
	PropNet:                  {Title: "Network properties", Description: "General network properties"},
	PropNetAddress:           {Title: "Address", Description: "Network address"},
	PropNetConnection:        {Title: "Connection", Description: "Connection status, connected, connecting, retrying, disconnected,..."},
	PropNetDomainname:        {Title: "Domain name", Description: "Domainname of the client"},
	PropNetGateway:           {Title: "Gateway", Description: "Network gateway address"},
	PropNetHostname:          {Title: "Hostname", Description: "Hostname of the client"},
	PropNetIP4:               {Title: "IP4 address", Description: "Device IP4 address"},
	PropNetIP6:               {Title: "IP6 address", Description: "Device IP6 address"},
	PropNetLatency:           {Title: "Network latency", Description: "Delay between hub and client"},
	PropNetMAC:               {Title: "MAC", Description: "Hardware MAC address"},
	PropNetMask:              {Title: "Netmask", Description: "Network mask. Example: 255.255.255.0 or 24/8"},
	PropNetPort:              {Title: "Port", Description: "Network port"},
	PropNetSignalstrength:    {Title: "Signal strength", Description: "Wireless signal strength"},
	PropNetSubnet:            {Title: "Subnet", Description: "Network subnet address. Example: 192.168.0.0"},
	PropStatusOnOff:          {Title: "On/off status", Description: ""},
	PropStatusOpenClosed:     {Title: "Open/Closed status", Description: ""},
	PropStatusStartedStopped: {Title: "Started/Stopped", Description: "Started or stopped status"},
	PropStatusYesNo:          {Title: "Yes/No", Description: "Status with yes or no value"},
	PropSwitch:               {Title: "Switch status", Description: ""},
	PropSwitchDimmer:         {Title: "Dimmer value", Description: ""},
	PropSwitchLight:          {Title: "Light switch", Description: ""},
	PropSwitchLocked:         {Title: "Lock", Description: "Electric lock status"},
	PropSwitchOnOff:          {Title: "On/Off switch", Description: ""},
}
