package units_test

import (
	"math"
	"strconv"
	"testing"

	"github.com/craftbyte-dev/crozeworks/units"
)

// FuzzParse feeds the quantity reader anything at all. It must never panic, never return
// a value it cannot write back, and a value written in a unit it knows must read back the
// same.
func FuzzParse(f *testing.F) {
	for _, s := range []string{"610 mm", "53 us gal", "12.5 C", "-40 F", "1e3 kg", "3 years", ".5 hl", "53 gal",
		"0x10 mm", "+7 cm", "1e308 hl", "inf l", "NaN mm", "  9 sq ft ", "1 lb/us gal", "1e307l"} {
		f.Add(s, int(units.Volume))
	}
	f.Fuzz(func(t *testing.T, text string, kind int) {
		k := units.Kind(((kind % 7) + 7) % 7)
		v, err := units.Parse(text, k)
		if err != nil {
			return
		}
		if math.IsNaN(v) || math.Abs(v) > units.Largest {
			t.Fatalf("%q read as %v", text, v)
		}
		if k == units.Temperature {
			if v < -273.15 {
				t.Fatalf("%q is below absolute zero: %v", text, v)
			}
			return
		}
		unit := units.Names(k)[0]
		back, err := units.Parse(strconv.FormatFloat(units.In(v, k, unit), 'g', -1, 64)+" "+unit, k)
		if err != nil {
			t.Fatalf("%q read as %v, which does not read back in %s: %v", text, v, unit, err)
		}
		if math.Abs(back-v) > 1e-9*math.Max(1, math.Abs(v)) {
			t.Fatalf("%q: %v read back as %v", text, v, back)
		}
	})
}
