package vocab

// type: UnitClasses
// namespace: hiveot
const (
	UnitAmpere            = "A"
	UnitCandela           = "cd"
	UnitCelcius           = "°C"
	UnitCentimeter        = "cm"
	UnitCentimeterPerHour = "cm/hr"
	UnitCount             = "#"
	UnitDegree            = "degree" // pi/180 rad(ians)
	UnitFahrenheit        = "°F"
	UnitFoot              = "ft"
	UnitForce             = "N" // newton
	UnitFrequency         = "Hz"
	UnitGallonUS          = "gal"    // US gal = 3.785411784 litres
	UnitGallonImperial    = "impgal" // Imperial gal = 1.20095 US gal = 4.54609L
	UnitHectoPascal       = "hPa"
	UnitKelvin            = "K"
	UnitKilogram          = "kg"
	UnitKilometerPerHour  = "kph"
	UnitKilowattHour      = "kwh"
	UnitLiter             = "L"
	UnitLumen             = "lm"
	UnitLux               = "lux"
	UnitInchMercury       = "inHg"
	UnitMeter             = "meter"
	UnitMeterPerSecond    = "m/s"
	UnitMilesPerHour      = "mph"
	UnitMilliBar          = "mbar"
	UnitMilliMeter        = "mm"
	UnitMillimeterPerHour = "mm/hr"
	UnitMilliSecond       = "msec"
	UnitMole              = "mol"
	UnitPascal            = "Pa"
	UnitPercent           = "%"
	UnitPound             = "lbs"
	UnitPpm               = "ppm"
	UnitPSI               = "psi"
	UnitRadian            = "rad" // 1 rad = 180/pi degree
	UnitSecond            = "s"
	UnitVolt              = "volt"
	UnitWatt              = "watt"
)

// end of UnitClasses

// UnitClassesMap maps symbol to title and description
var UnitClassesMap = map[string]struct {
	Title       string
	Description string
}{
	UnitAmpere:            {Title: "Ampere", Description: "Electrical current in Amperes based on the elementary charge flow per second"},
	UnitCandela:           {Title: "Candela", Description: "SI unit of luminous intensity in a given direction. Roughly the same brightness as the common candle."},
	UnitCelcius:           {Title: "Celcius", Description: "Temperature in Celcius"},
	UnitCentimeter:        {Title: "Centimeter", Description: "Unit of length. 1cm is 0.01 meters"},
	UnitCount:             {Title: "Count", Description: "Number of units counted"},
	UnitDegree:            {Title: "Degree", Description: "Angle in 0-360 degrees"},
	UnitFahrenheit:        {Title: "Fahrenheit", Description: "Temperature in Fahrenheit. 1 Fahrenheit is -17.2222 Celcius"},
	UnitFoot:              {Title: "Foot", Description: "Imperial unit of distance. 1 foot equals 0.3048 meters"},
	UnitGallonUS:          {Title: "US Gallon", Description: "Unit of volume. 1 US liquid gallon is 3.78541 liters. 1 US dry gallon is 4.405 liters. "},
	UnitGallonImperial:    {Title: "Imperial Gallon", Description: "Unit of volume. 1 Imperial gallon is 4.54609 liters. "},
	UnitHectoPascal:       {Title: "Hecto-Pascal", Description: "SI unit of atmospheric pressure. Equal to 100 pascal and 1 millibar."},
	UnitKelvin:            {Title: "Kelvin", Description: "SI unit of thermodynamic temperature. 0 K represents absolute zero, the absence of all heat. 0 C equals +273.15K"},
	UnitKilogram:          {Title: "Kilogram", Description: ""},
	UnitKilometerPerHour:  {Title: "Km per hour", Description: "Speed in kilometers per hour"},
	UnitKilowattHour:      {Title: "Kilowatt-hour", Description: "non-SI unit of energy equivalent to 3.6 megajoules."},
	UnitLiter:             {Title: "Liter", Description: "SI unit of volume equivalent to 1 cubic decimeter."},
	UnitLumen:             {Title: "Lumen", Description: "SI unit luminous flux. Measure of perceived power of visible light. 1lm = 1 cd steradian"},
	UnitLux:               {Title: "Lux", Description: "SI unit illuminance. Equal to 1 lumen per square meter."},
	UnitInchMercury:       {Title: "Mercury", Description: "Unit of atmospheric pressure in the United States. 1 Hg equals 33.8639 mbar."},
	UnitMeter:             {Title: "Meter", Description: "Distance in meters. 1m=c/299792458"},
	UnitMeterPerSecond:    {Title: "Meters per second", Description: "SI unit of speed in meters per second"},
	UnitMilesPerHour:      {Title: "Miles per hour", Description: "Speed in miles per hour"},
	UnitMilliBar:          {Title: "millibar", Description: "Metric unit of pressure. 1/1000th of a bar. Equal to 100 pascals. Amount of force it takes to move an object weighing a gram, one centimeter in one second."},
	UnitMilliMeter:        {Title: "Millimeter", Description: "Unit of length; 1mm is 0.001 meters"},
	UnitMillimeterPerHour: {Title: "Millimeter per hour", Description: "Millimeters per hour"},
	UnitMilliSecond:       {Title: "millisecond", Description: "Unit of time in milli-seconds. Equal to 1/1000 of a second."},
	UnitMole:              {Title: "Mole", Description: "SI unit of measurement for amount of substance. Eg, molecules."},
	UnitPascal:            {Title: "Pascal", Description: "SI unit of pressure. Equal to 1 newton of force applied over 1 square meter."},
	UnitPercent:           {Title: "Percent", Description: "Fractions of 100"},
	UnitPound:             {Title: "Pound", Description: "Imperial unit of weight. Equivalent to 0.453592 Kg. 1 Kg is 2.205 lbs"},
	UnitPpm:               {Title: "PPM", Description: "Parts per million"},
	UnitPSI:               {Title: "PSI", Description: "Unit of pressure. Pounds of force per square inch. 1PSI equals 6984 Pascals."},
	UnitRadian:            {Title: "Radian", Description: "Angle in 0-2pi"},
	UnitSecond:            {Title: "Second", Description: "SI unit of time based on caesium frequency"},
	UnitVolt:              {Title: "Volt", Description: "SI unit of electric potential; Energy consumption of 1 joule per electric charge of one coulomb"},
	UnitWatt:              {Title: "Watt", Description: "SI unit of power. Equal to 1 joule per second; or work performed when a current of 1 ampere flows across an electric potential of one volt."},
}
