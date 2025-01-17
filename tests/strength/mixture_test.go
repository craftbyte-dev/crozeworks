package strength_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/strength"
)

func TestComponentDensities(t *testing.T) {
	near(t, strength.WaterDensity(20), 998.21, 0.01, "water at 20")
	near(t, strength.WaterDensity(4), 999.97, 0.01, "water at 4")
	near(t, strength.EthanolDensity(20), 789.24, 1e-9, "ethanol at 20")
	if strength.EthanolDensity(30) >= strength.EthanolDensity(10) {
		t.Fatal("ethanol must expand when warmed")
	}
}

func TestContractionPeaksNearHalf(t *testing.T) {
	near(t, strength.Contraction(0.5), 0.036, 1e-9, "half and half")
	if strength.Contraction(0) != 0 || strength.Contraction(1) != 0 {
		t.Fatal("pure liquids do not contract")
	}
	if strength.Contraction(0.6) <= strength.Contraction(0.4) {
		t.Fatal("the loss should lean to the stronger side")
	}
}

func TestFromStrengthRoundTrips(t *testing.T) {
	for _, abv := range []float64{0, 0.05, 0.4, 0.635, 0.95, 1} {
		m := strength.FromStrength(200, abv)
		near(t, m.Volume(20), 200, 1e-9, "volume")
		near(t, m.Strength(), abv, 1e-9, "strength")
		near(t, m.Alcohol(), 200*abv, 1e-9, "alcohol")
	}
	if (strength.FromStrength(0, 0.5) != strength.Mix{}) {
		t.Fatal("no spirit is no mix")
	}
}

func TestDensityMatchesTheTablesClosely(t *testing.T) {
	// round figures from the alcoholometric tables at 20 C
	near(t, strength.Density(0, 20), 998.2, 0.1, "water")
	near(t, strength.Density(0.40, 20), 948.0, 2, "40 percent")
	near(t, strength.Density(0.50, 20), 930.0, 2, "50 percent")
	near(t, strength.Density(1, 20), 789.2, 0.1, "ethanol")
	for abv := 0.0; abv < 1; abv += 0.05 {
		if strength.Density(abv+0.05, 20) >= strength.Density(abv, 20) {
			t.Fatalf("density must fall as strength rises, at %v", abv)
		}
	}
}

func TestMixingTwoStrengthsShrinks(t *testing.T) {
	// a litre of ethanol and a litre of water make less than two litres
	m := strength.FromStrength(1, 1).Add(strength.FromStrength(1, 0))
	v := m.Volume(20)
	if v >= 2 || v < 1.9 {
		t.Fatalf("got %v litres", v)
	}
	near(t, m.Alcohol(), 1, 1e-9, "alcohol is conserved")
	if m.Strength() <= 0.5 {
		t.Fatalf("the shrink should raise the strength above half, got %v", m.Strength())
	}
}

func TestWarmSpiritTakesMoreRoom(t *testing.T) {
	m := strength.FromStrength(200, 0.635)
	if m.Volume(30) <= m.Volume(20) || m.Volume(5) >= m.Volume(20) {
		t.Fatal("spirit expands as it warms")
	}
}

func TestByWeightAndScale(t *testing.T) {
	m := strength.FromStrength(100, 0.4)
	near(t, m.ByWeight(), 0.333, 0.005, "40 percent is about a third by weight")
	h := m.Scale(0.5)
	near(t, h.Volume(20), 50, 1e-9, "half")
	near(t, h.Strength(), 0.4, 1e-9, "same strength")
	if (strength.Mix{}).ByWeight() != 0 || (strength.Mix{}).Strength() != 0 {
		t.Fatal("empty mix")
	}
}

func TestFromDensityInvertsDensity(t *testing.T) {
	for _, temp := range []float64{5, 20, 35} {
		for _, abv := range []float64{0.1, 0.4, 0.62, 0.9} {
			got, err := strength.FromDensity(strength.Density(abv, temp), temp)
			if err != nil {
				t.Fatal(err)
			}
			near(t, got, abv, 1e-6, "inverse")
		}
	}
	if _, err := strength.FromDensity(1100, 20); err == nil || !strings.Contains(err.Error(), "not between water") {
		t.Fatalf("got %v", err)
	}
	if _, err := strength.FromDensity(950, 60); err == nil || !strings.Contains(err.Error(), "outside") {
		t.Fatalf("got %v", err)
	}
}
