package blend_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/blend"
	"github.com/craftbyte-dev/crozeworks/strength"
)

func TestWaterReachesTheTarget(t *testing.T) {
	water, result, err := blend.Water(100, 0.6, 0.4)
	if err != nil {
		t.Fatal(err)
	}
	near(t, result, 150, 1e-9, "the alcohol fixes the result")
	m := strength.FromStrength(100, 0.6)
	m.Water += water / 1000 * strength.WaterDensity(20)
	near(t, m.Strength(), 0.4, 1e-9, "strength")
	near(t, m.Volume(20), 150, 1e-6, "volume")
	// the shrink means more water than the fifty litres the volumes differ by
	if water <= 50 || water > 52 {
		t.Fatalf("water %v", water)
	}
}

func TestWaterRefusesNonsense(t *testing.T) {
	cases := []struct {
		l, from, to float64
		want        string
	}{
		{0, 0.6, 0.4, "no spirit"},
		{10, 0.4, 0.6, "cannot take"},
		{10, 0.6, 0, "cannot take"},
	}
	for _, c := range cases {
		if _, _, err := blend.Water(c.l, c.from, c.to); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%+v: got %v", c, err)
		}
	}
	w, r, err := blend.Water(10, 0.5, 0.5)
	if err != nil || w > 1e-6 || r != 10 {
		t.Fatalf("no reduction: %v %v %v", w, r, err)
	}
}

func TestStages(t *testing.T) {
	steps, err := blend.Stages(500, 0.635, 0.46, 0.05)
	if err != nil {
		t.Fatal(err)
	}
	if len(steps) != 4 {
		t.Fatalf("%d stages for 17.5 points at 5 a stage", len(steps))
	}
	near(t, steps[0].From, 0.635, 0, "starts at cask strength")
	near(t, steps[3].To, 0.46, 1e-12, "ends at bottling strength")
	water := 0.0
	for i, s := range steps {
		if s.From-s.To > 0.05+1e-12 {
			t.Fatalf("stage %d takes %v", i, s.From-s.To)
		}
		water += s.Water
	}
	whole, result, _ := blend.Water(500, 0.635, 0.46)
	near(t, water, whole, 1e-6, "staging adds the same water in all")
	near(t, steps[3].Volume, result, 1e-9, "and ends at the same volume")
	one, _ := blend.Stages(100, 0.5, 0.48, 0.05)
	if len(one) != 1 {
		t.Fatal("a small reduction is one stage")
	}
	if _, err := blend.Stages(100, 0.5, 0.4, 0); err == nil {
		t.Fatal("zero step accepted")
	}
	if _, err := blend.Stages(100, 0.4, 0.5, 0.05); err == nil {
		t.Fatal("raising the strength accepted")
	}
}

func TestBottles(t *testing.T) {
	n, left, err := blend.Bottles(690.2, 0.7)
	if err != nil {
		t.Fatal(err)
	}
	if n != 986 {
		t.Fatalf("bottles %d", n)
	}
	near(t, left, 0, 0.3, "left over")
	n, left, _ = blend.Bottles(2.1, 0.7)
	if n != 3 || left > 1e-9 {
		t.Fatalf("exactly three: %d %v", n, left)
	}
	if _, _, err := blend.Bottles(10, 0); err == nil {
		t.Fatal("no size accepted")
	}
	if _, _, err := blend.Bottles(-1, 0.7); err == nil {
		t.Fatal("negative accepted")
	}
}
