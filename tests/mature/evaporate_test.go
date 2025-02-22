package mature_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/mature"
	"github.com/craftbyte-dev/crozeworks/strength"
)

func near(t *testing.T, got, want, tol float64, what string) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("%s: got %v, want %v (within %v)", what, got, want, tol)
	}
}

var barrel = mature.Cask{Volume: 199.6, Surface: 1.8}

func TestActivities(t *testing.T) {
	ae, aw := mature.Activities(strength.FromStrength(200, 0.635))
	// ethanol is far more active in water than its share alone would make it
	if ae < 0.45 || ae > 0.6 || aw < 0.78 || aw > 0.88 {
		t.Fatalf("activities %v %v", ae, aw)
	}
	ae, aw = mature.Activities(strength.Mix{Ethanol: 1})
	if ae != 1 || aw != 0 {
		t.Fatal("pure ethanol")
	}
	ae, aw = mature.Activities(strength.Mix{Water: 1})
	if ae != 0 || aw != 1 {
		t.Fatal("pure water")
	}
	if ae, aw := mature.Activities(strength.Mix{}); ae != 0 || aw != 0 {
		t.Fatal("nothing")
	}
}

func year(t *testing.T, temp, humidity float64) mature.State {
	t.Helper()
	states, err := mature.Evaporate(barrel, strength.FromStrength(barrel.Volume, 0.635),
		mature.Steady(temp, humidity), mature.DefaultRates, 365, 365)
	if err != nil {
		t.Fatal(err)
	}
	return states[len(states)-1]
}

func TestScottishYearMeetsTheCalibration(t *testing.T) {
	s := year(t, 9.5, 0.88)
	near(t, s.Volume(), barrel.Volume*0.98, 0.4, "two percent a year")
	near(t, s.Strength(), 0.631, 0.0015, "falls 0.4 of a point")
}

func TestHotDryAirRaisesTheStrength(t *testing.T) {
	s := year(t, 26, 0.5)
	if s.Strength() <= 0.635 {
		t.Fatalf("a hot dry year should raise the strength, got %v", s.Strength())
	}
	if s.Volume() > barrel.Volume*0.95 {
		t.Fatalf("and lose far more: %v", s.Volume())
	}
}

func TestTropicalYearLosesMuch(t *testing.T) {
	s := year(t, 27.5, 0.78)
	loss := 1 - s.Volume()/barrel.Volume
	if loss < 0.05 || loss > 0.1 {
		t.Fatalf("the tropics take five to ten percent a year, got %v", loss)
	}
}

func TestLossesNeverGoNegative(t *testing.T) {
	r := mature.Rates{Water: 50, Ethanol: 50}
	m := strength.FromStrength(1, 0.5)
	e, w := r.Loss(m, 100, mature.Steady(30, 0.1)(0))
	if e > m.Ethanol || w > m.Water {
		t.Fatal("a cask cannot lose more than it holds")
	}
}

func TestEvaporateReportsAtIntervals(t *testing.T) {
	states, err := mature.Evaporate(barrel, strength.FromStrength(190, 0.6), mature.Steady(12, 0.8),
		mature.DefaultRates, 100, 30)
	if err != nil {
		t.Fatal(err)
	}
	days := []float64{0, 30, 60, 90, 100}
	if len(states) != len(days) {
		t.Fatalf("got %d states", len(states))
	}
	for i, s := range states {
		if s.Day != days[i] {
			t.Fatalf("state %d on day %v", i, s.Day)
		}
		if i > 0 && s.Volume() >= states[i-1].Volume() {
			t.Fatal("a cask only loses")
		}
	}
}

func TestEvaporateRefusesNonsense(t *testing.T) {
	fill := strength.FromStrength(100, 0.6)
	cases := []struct {
		c              mature.Cask
		fill           strength.Mix
		days, interval int
		want           string
	}{
		{mature.Cask{Volume: 100}, fill, 10, 1, "needs a volume and a surface"},
		{barrel, fill, -1, 1, "whole days"},
		{barrel, fill, 10, 0, "whole days"},
		{barrel, strength.FromStrength(300, 0.6), 10, 1, "does not fit"},
	}
	for _, c := range cases {
		_, err := mature.Evaporate(c.c, c.fill, mature.Steady(10, 0.8), mature.DefaultRates, c.days, c.interval)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%+v: got %v", c, err)
		}
	}
}
