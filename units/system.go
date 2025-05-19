package units

import (
	"fmt"
	"strings"
)

// Factor is the base value of one unit of a kind, and whether the unit is known.
// Temperatures have no factor, since they are read with an offset.
func Factor(kind Kind, unit string) (float64, bool) {
	f, ok := factors[kind][strings.ToLower(unit)]
	return f, ok
}

// Litres is the litres in one unit of volume the program names, such as "us gal".
func Litres(unit string) float64 {
	f, _ := Factor(Volume, unit)
	return f
}

// In converts a base value to the named unit. It panics on a unit it does not know, since
// the units it is called with are written in the program, not read.
func In(v float64, kind Kind, unit string) float64 {
	if kind == Temperature {
		t, ok := temperatures[strings.ToLower(unit)]
		if !ok {
			panic(fmt.Sprintf("units: no temperature unit %q", unit))
		}
		return v/t[1] - t[0]
	}
	f, ok := Factor(kind, unit)
	if !ok {
		panic(fmt.Sprintf("units: no %v unit %q", kind, unit))
	}
	return v / f
}

// Format writes a base value in the named unit to the given decimals, never as -0.
func Format(v float64, kind Kind, unit string, decimals int) string {
	return Number(In(v, kind, unit), decimals) + " " + unit
}

// System is the set of units a report is written in.
type System struct {
	Name                                     string
	Length, Volume, Mass, Temperature, Area  string
	Density                                  string
	LengthDecimals, VolumeDecimals, Decimals int
}

// The systems a warehouse file can ask its reports in. The imperial system keeps
// kilograms and Celsius, as British warehouses do, and gauges in imperial gallons.
var (
	Metric = System{Name: "si", Length: "mm", Volume: "l", Mass: "kg", Temperature: "C",
		Area: "m2", Density: "kg/m3", LengthDecimals: 0, VolumeDecimals: 1, Decimals: 1}
	US = System{Name: "us", Length: "in", Volume: "us gal", Mass: "lb", Temperature: "F",
		Area: "ft2", Density: "lb/us gal", LengthDecimals: 2, VolumeDecimals: 2, Decimals: 1}
	Imperial = System{Name: "imperial", Length: "in", Volume: "imp gal", Mass: "kg",
		Temperature: "C", Area: "ft2", Density: "kg/m3", LengthDecimals: 2, VolumeDecimals: 2,
		Decimals: 1}
)

// SystemNamed returns the system for "si", "us" or "imperial".
func SystemNamed(name string) (System, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "si", "metric":
		return Metric, nil
	case "us":
		return US, nil
	case "imperial", "uk", "imp":
		return Imperial, nil
	}
	return System{}, fmt.Errorf("units %q is not si, us or imperial", name)
}

// Unit is the system's unit for a kind.
func (s System) Unit(kind Kind) string {
	switch kind {
	case Length:
		return s.Length
	case Volume:
		return s.Volume
	case Mass:
		return s.Mass
	case Temperature:
		return s.Temperature
	case Area:
		return s.Area
	case Density:
		return s.Density
	}
	return "days"
}

// decimalsFor is how finely the system writes a kind.
func (s System) decimalsFor(kind Kind) int {
	switch kind {
	case Length:
		return s.LengthDecimals
	case Volume:
		return s.VolumeDecimals
	case Duration:
		return 0
	}
	return s.Decimals
}

// Show writes a base value in the system's unit for its kind to the given decimals.
func (s System) Show(v float64, kind Kind, decimals int) string {
	return Format(v, kind, s.Unit(kind), decimals)
}

// Write writes a base value in the system's unit for its kind, as finely as the system
// usually writes that kind.
func (s System) Write(v float64, kind Kind) string {
	return Format(v, kind, s.Unit(kind), s.decimalsFor(kind))
}

// Age writes a number of days as years and months, the way an age statement reads.
func Age(days float64) string {
	if days < 0 {
		days = 0
	}
	months := int(days/(Year/12) + 1e-9)
	y, m := months/12, months%12
	switch {
	case y == 0 && m == 0:
		return fmt.Sprintf("%d days", int(days))
	case y == 0:
		return plural(m, "month")
	case m == 0:
		return plural(y, "year")
	}
	return plural(y, "year") + " " + plural(m, "month")
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
}
