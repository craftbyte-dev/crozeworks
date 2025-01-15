package units_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/units"
)

func TestSystemNamed(t *testing.T) {
	cases := map[string]string{"": "si", "SI": "si", "metric": "si", "us": "us", "UK": "imperial",
		"imperial": "imperial", " imp ": "imperial"}
	for in, want := range cases {
		s, err := units.SystemNamed(in)
		if err != nil || s.Name != want {
			t.Fatalf("SystemNamed(%q) = %q, %v; want %q", in, s.Name, err, want)
		}
	}
	if _, err := units.SystemNamed("cubits"); err == nil || !strings.Contains(err.Error(), "not si, us or imperial") {
		t.Fatalf("want an error, got %v", err)
	}
}

func TestWriteUsesTheSystemsUnits(t *testing.T) {
	cases := []struct {
		sys  units.System
		v    float64
		kind units.Kind
		want string
	}{
		{units.Metric, 200, units.Volume, "200.0 l"},
		{units.US, 200, units.Volume, "52.83 us gal"},
		{units.Imperial, 200, units.Volume, "43.99 imp gal"},
		{units.Metric, 0.635, units.Length, "635 mm"},
		{units.US, 0.635, units.Length, "25.00 in"},
		{units.US, 15, units.Temperature, "59.0 F"},
		{units.Imperial, 15, units.Temperature, "15.0 C"},
		{units.US, 45.359237, units.Mass, "100.0 lb"},
		{units.Metric, 950, units.Density, "950.0 kg/m3"},
		{units.Metric, 3, units.Duration, "3 days"},
	}
	for _, c := range cases {
		if got := c.sys.Write(c.v, c.kind); got != c.want {
			t.Fatalf("%s %v %v: got %q, want %q", c.sys.Name, c.v, c.kind, got, c.want)
		}
	}
}

func TestShowTakesDecimals(t *testing.T) {
	if got := units.Metric.Show(0.6351, units.Length, 2); got != "635.10 mm" {
		t.Fatalf("got %q", got)
	}
}

func TestInRoundTripsEveryUnit(t *testing.T) {
	for _, kind := range []units.Kind{units.Length, units.Volume, units.Mass, units.Area, units.Density, units.Duration} {
		for _, n := range units.Names(kind) {
			v, err := units.Parse("7.5 "+n, kind)
			if err != nil {
				t.Fatal(err)
			}
			near(t, units.In(v, kind, n), 7.5, 1e-9, n)
		}
	}
	for _, n := range []string{"C", "F", "K"} {
		v, err := units.Parse("41 "+n, units.Temperature)
		if err != nil {
			t.Fatal(err)
		}
		near(t, units.In(v, units.Temperature, n), 41, 1e-9, n)
	}
}

func TestInPanicsOnAnUnknownUnit(t *testing.T) {
	for _, kind := range []units.Kind{units.Volume, units.Temperature} {
		func() {
			defer func() {
				if recover() == nil {
					t.Fatalf("no panic for %v", kind)
				}
			}()
			units.In(1, kind, "smoots")
		}()
	}
}

func TestFactor(t *testing.T) {
	f, ok := units.Factor(units.Volume, "US GAL")
	if !ok || f != units.USGallon {
		t.Fatalf("got %v %v", f, ok)
	}
	if _, ok := units.Factor(units.Temperature, "C"); ok {
		t.Fatal("a temperature has no factor")
	}
}

func TestAgeReadsLikeAStatement(t *testing.T) {
	cases := map[float64]string{
		0:                     "0 days",
		20:                    "20 days",
		31:                    "1 month",
		75:                    "2 months",
		units.Year:            "1 year",
		3*units.Year + 1:      "3 years",
		12*units.Year + 200:   "12 years 6 months",
		units.Year + 31:       "1 year 1 month",
		-5:                    "0 days",
		2*units.Year - 0.0001: "1 year 11 months",
	}
	for days, want := range cases {
		if got := units.Age(days); got != want {
			t.Fatalf("Age(%v) = %q, want %q", days, got, want)
		}
	}
}
