package regauge_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/regauge"
	"github.com/craftbyte-dev/crozeworks/strength"
)

func near(t *testing.T, got, want, tol float64, what string) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("%s: got %v, want %v (within %v)", what, got, want, tol)
	}
}

func TestWeighRoundTripsGross(t *testing.T) {
	gross := regauge.Gross(62, 230, 0.619)
	r, err := regauge.Weigh(regauge.Weighing{Gross: gross, Tare: 62, Strength: 0.619})
	if err != nil {
		t.Fatal(err)
	}
	near(t, r.Litres, 230, 1e-9, "litres")
	near(t, r.Alcohol, 230*0.619, 1e-9, "alcohol")
	near(t, r.Density, strength.Density(0.619, 20), 1e-12, "density")
	near(t, r.Net, gross-62, 1e-12, "net")
}

func TestAFullHogshead(t *testing.T) {
	// a full hogshead of new make weighs about 290 kg
	g := regauge.Gross(62, 248, 0.635)
	if g < 280 || g > 300 {
		t.Fatalf("gross %v kg", g)
	}
}

func TestWeighMistakes(t *testing.T) {
	cases := []struct {
		w    regauge.Weighing
		want string
	}{
		{regauge.Weighing{Tare: 60, Strength: 0.6}, "gross weight and the tare"},
		{regauge.Weighing{Gross: 60, Tare: 60, Strength: 0.6}, "the cask is empty"},
		{regauge.Weighing{Gross: 260, Tare: 60}, "strength"},
		{regauge.Weighing{Gross: 260, Tare: 60, Strength: 1.5}, "strength"},
	}
	for _, c := range cases {
		if _, err := regauge.Weigh(c.w); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%+v: got %v", c.w, err)
		}
	}
}

func TestSoakedAndCheck(t *testing.T) {
	near(t, regauge.Soaked(5, 0.625), 5*strength.Density(0.625, 20)/1000, 1e-12, "soaked")
	// a dry tare on a new barrel counts its soaked spirit as contents
	tare := 52.0
	soaked := regauge.Soaked(4.6, 0.625)
	gross := regauge.Gross(tare+soaked, 180, 0.625)
	over, err := regauge.Check(regauge.Weighing{Gross: gross, Tare: tare, Strength: 0.625}, 180)
	if err != nil {
		t.Fatal(err)
	}
	near(t, over, -4.6, 1e-9, "the dip reads the soak short")
	if _, err := regauge.Check(regauge.Weighing{}, 180); err == nil {
		t.Fatal("empty weighing accepted")
	}
}
