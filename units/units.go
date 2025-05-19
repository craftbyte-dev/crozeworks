// Package units reads and writes the quantities a cooper and a warehouse keeper work in.
//
// Values are held in SI-like base units: metres, litres, kilograms, degrees Celsius,
// days, square metres and kilograms a cubic metre. A file can be written in metric, US
// or imperial units, or a mix, and every reader goes through Parse so a missing or wrong
// unit is reported the same way everywhere. Gallons are refused unless the reader says
// which: a US gallon is about five sixths of an imperial one, and a cask gauged in the
// wrong one is out by a fifth.
package units

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Kind is what a quantity measures.
type Kind int

const (
	Length Kind = iota
	Volume
	Mass
	Temperature
	Duration
	Area
	Density
)

var kindNames = [...]string{"length", "volume", "mass", "temperature", "duration", "area", "density"}

func (k Kind) String() string {
	if k < 0 || int(k) >= len(kindNames) {
		return fmt.Sprintf("Kind(%d)", int(k))
	}
	return kindNames[k]
}

// Conversion factors to the base units.
const (
	Inch      = 0.0254
	Foot      = 0.3048
	Pound     = 0.45359237
	USGallon  = 3.785411784
	ImpGallon = 4.54609
	// BoardFoot is the American lumber measure, a foot square and an inch thick, litres.
	BoardFoot = 144 * Inch * Inch * Inch * 1000
	Year      = 365.25
)

var factors = map[Kind]map[string]float64{
	Length: {
		"m": 1, "metre": 1, "metres": 1, "meter": 1, "meters": 1,
		"mm": 0.001, "cm": 0.01,
		"in": Inch, "inch": Inch, "inches": Inch, "ft": Foot, "foot": Foot, "feet": Foot,
	},
	Volume: {
		"l": 1, "litre": 1, "litres": 1, "liter": 1, "liters": 1, "ml": 0.001, "cl": 0.01,
		"hl": 100, "m3": 1000, "m^3": 1000,
		"us gal": USGallon, "usgal": USGallon, "us gallon": USGallon, "us gallons": USGallon,
		"imp gal": ImpGallon, "impgal": ImpGallon, "uk gal": ImpGallon, "imp gallon": ImpGallon,
		"imp gallons": ImpGallon, "uk gallons": ImpGallon,
		"bf": BoardFoot, "board foot": BoardFoot, "board feet": BoardFoot,
	},
	Mass: {
		"kg": 1, "g": 0.001, "t": 1000, "tonne": 1000, "tonnes": 1000,
		"lb": Pound, "lbs": Pound, "pound": Pound, "pounds": Pound,
	},
	Duration: {
		"d": 1, "day": 1, "days": 1, "wk": 7, "week": 7, "weeks": 7,
		"y": Year, "yr": Year, "yrs": Year, "year": Year, "years": Year,
		"mo": Year / 12, "month": Year / 12, "months": Year / 12,
	},
	Area: {
		"m2": 1, "m^2": 1, "cm2": 1e-4, "mm2": 1e-6,
		"ft2": Foot * Foot, "sq ft": Foot * Foot, "in2": Inch * Inch, "sq in": Inch * Inch,
	},
	Density: {
		"kg/m3": 1, "kg/m^3": 1, "g/ml": 1000, "g/cm3": 1000, "kg/l": 1000,
		"lb/ft3": Pound / (Foot * Foot * Foot), "lb/us gal": Pound / USGallon * 1000,
	},
}

// temperatures are read as an offset and a scale to Celsius.
var temperatures = map[string][2]float64{
	"c": {0, 1}, "°c": {0, 1}, "degc": {0, 1},
	"f": {-32, 5.0 / 9}, "°f": {-32, 5.0 / 9}, "degf": {-32, 5.0 / 9},
	"k": {-273.15, 1},
}

// examples are named in the message for a quantity written without a unit.
var examples = map[Kind]string{
	Length: "mm or in", Volume: "l or us gal", Mass: "kg or lb", Temperature: "C or F",
	Duration: "days or years", Area: "m2 or ft2", Density: "kg/m3 or g/ml",
}

// Largest is the largest quantity read in any unit's base, far beyond any cask, warehouse
// or age, so that a value can always be written in the smallest unit without overflow.
const Largest = 1e15

var number = regexp.MustCompile(`^[-+]?(\d+(\.\d*)?|\.\d+)([eE][-+]?\d+)?`)

// Parse reads a quantity such as "610 mm", "53 us gal" or "12.5 C" and returns it in the
// base unit of its kind.
func Parse(text string, kind Kind) (float64, error) {
	s := strings.TrimSpace(text)
	num := number.FindString(s)
	if num == "" {
		return 0, fmt.Errorf("%q is not a %v: it does not start with a number", text, kind)
	}
	v, err := strconv.ParseFloat(num, 64)
	if err != nil || math.IsInf(v, 0) || math.IsNaN(v) {
		return 0, fmt.Errorf("%q is not a %v: %s is out of range", text, kind, num)
	}
	unit := strings.ToLower(strings.Join(strings.Fields(s[len(num):]), " "))
	if unit == "" {
		return 0, fmt.Errorf("%q needs a unit of %v, such as %s", text, kind, examples[kind])
	}
	if kind == Temperature {
		t, ok := temperatures[unit]
		if !ok {
			return 0, fmt.Errorf("%q is not a temperature: %q is not C, F or K", text, unit)
		}
		c := (v + t[0]) * t[1]
		if math.Abs(c) > Largest {
			return 0, fmt.Errorf("%q is out of range for a temperature", text)
		}
		if c < -273.15 {
			return 0, fmt.Errorf("%q is below absolute zero", text)
		}
		return c, nil
	}
	table, ok := factors[kind]
	if !ok {
		return 0, fmt.Errorf("no quantity of kind %v", kind)
	}
	if kind == Volume && (unit == "gal" || unit == "gallon" || unit == "gallons") {
		return 0, fmt.Errorf("%q could be US or imperial gallons: write us gal or imp gal", text)
	}
	f, ok := table[unit]
	if !ok {
		return 0, fmt.Errorf("%q is not a %v: %q is not a unit of %v (%s)",
			text, kind, unit, kind, strings.Join(Names(kind), ", "))
	}
	if r := v * f; math.Abs(r) > Largest {
		return 0, fmt.Errorf("%q is out of range for a %v", text, kind)
	}
	return v * f, nil
}

// Positive reads a quantity that must be greater than zero.
func Positive(text string, kind Kind) (float64, error) {
	v, err := Parse(text, kind)
	if err != nil {
		return 0, err
	}
	if v <= 0 {
		return 0, fmt.Errorf("%q must be more than zero", text)
	}
	return v, nil
}

// Names lists the units of a kind in order.
func Names(kind Kind) []string {
	var out []string
	if kind == Temperature {
		for n := range temperatures {
			out = append(out, n)
		}
	} else {
		for n := range factors[kind] {
			out = append(out, n)
		}
	}
	sort.Strings(out)
	return out
}

// Number writes a plain number to the given decimals, never as -0.
func Number(x float64, decimals int) string {
	s := strconv.FormatFloat(x, 'f', decimals, 64)
	if strings.Trim(s, "-0.") == "" {
		s = strings.TrimPrefix(s, "-")
	}
	return s
}
