package units_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/units"
)

func near(t *testing.T, got, want, tol float64, what string) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("%s: got %v, want %v (within %v)", what, got, want, tol)
	}
}

func TestParseReadsEachKind(t *testing.T) {
	cases := []struct {
		text string
		kind units.Kind
		want float64
	}{
		{"610 mm", units.Length, 0.61},
		{"24in", units.Length, 0.6096},
		{"35 inches", units.Length, 0.889},
		{"200 l", units.Volume, 200},
		{"53 us gal", units.Volume, 200.6268},
		{"55 imp gal", units.Volume, 250.035},
		{"2.25 hl", units.Volume, 225},
		{"70 cl", units.Volume, 0.7},
		{"45 kg", units.Mass, 45},
		{"110 lb", units.Mass, 49.8952},
		{"3 years", units.Duration, 1095.75},
		{"6 months", units.Duration, 182.625},
		{"2 weeks", units.Duration, 14},
		{"1.2 m2", units.Area, 1.2},
		{"0.95 g/ml", units.Density, 950},
		{"12.5 C", units.Temperature, 12.5},
		{"59 F", units.Temperature, 15},
		{"293.15 K", units.Temperature, 20},
	}
	for _, c := range cases {
		got, err := units.Parse(c.text, c.kind)
		if err != nil {
			t.Fatalf("%s: %v", c.text, err)
		}
		near(t, got, c.want, 1e-3, c.text)
	}
}

func TestParseAcceptsSpacingAndCase(t *testing.T) {
	for _, text := range []string{"53 US GAL", "53  us   gal", " 53 us gal ", "53 USgal"} {
		v, err := units.Parse(text, units.Volume)
		if err != nil {
			t.Fatalf("%q: %v", text, err)
		}
		near(t, v, 53*units.USGallon, 1e-9, text)
	}
}

func TestParseRefusesABareGallon(t *testing.T) {
	_, err := units.Parse("53 gal", units.Volume)
	if err == nil || !strings.Contains(err.Error(), "us gal or imp gal") {
		t.Fatalf("want the gallon to be refused, got %v", err)
	}
}

func TestParseExplainsMistakes(t *testing.T) {
	cases := []struct {
		text string
		kind units.Kind
		want string
	}{
		{"mm 610", units.Length, "does not start with a number"},
		{"610", units.Length, "needs a unit of length, such as mm or in"},
		{"610 furlongs", units.Length, `"furlongs" is not a unit of length`},
		{"20 R", units.Temperature, "is not C, F or K"},
		{"-300 C", units.Temperature, "below absolute zero"},
		{"1e999 mm", units.Length, "out of range"},
		{"1e307 l", units.Volume, "out of range for a volume"},
		{"1e300 C", units.Temperature, "out of range for a temperature"},
	}
	for _, c := range cases {
		_, err := units.Parse(c.text, c.kind)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%q: want an error with %q, got %v", c.text, c.want, err)
		}
	}
}

func TestPositiveRefusesZero(t *testing.T) {
	if _, err := units.Positive("0 l", units.Volume); err == nil {
		t.Fatal("zero litres passed as positive")
	}
	if v, err := units.Positive("1 l", units.Volume); err != nil || v != 1 {
		t.Fatalf("got %v %v", v, err)
	}
}

func TestNamesAreSortedAndComplete(t *testing.T) {
	names := units.Names(units.Temperature)
	if len(names) != 7 {
		t.Fatalf("want seven temperature units, got %v", names)
	}
	for i := 1; i < len(names); i++ {
		if names[i-1] > names[i] {
			t.Fatalf("not sorted: %v", names)
		}
	}
	for _, n := range units.Names(units.Volume) {
		if _, err := units.Parse("1 "+n, units.Volume); err != nil {
			t.Fatalf("listed unit %q does not parse: %v", n, err)
		}
	}
}

func TestNumberNeverWritesMinusZero(t *testing.T) {
	cases := map[float64]string{-0.0001: "0.00", 0: "0.00", 1.005: "1.00", -2.5: "-2.50"}
	for v, want := range cases {
		if got := units.Number(v, 2); got != want {
			t.Fatalf("Number(%v) = %q, want %q", v, got, want)
		}
	}
}

func TestKindNames(t *testing.T) {
	if units.Density.String() != "density" || units.Kind(42).String() != "Kind(42)" {
		t.Fatal("kind names")
	}
}
