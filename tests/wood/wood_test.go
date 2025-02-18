package wood_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cask"
	"github.com/craftbyte-dev/crozeworks/wood"
)

func near(t *testing.T, got, want, tol float64, what string) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("%s: got %v, want %v (within %v)", what, got, want, tol)
	}
}

func TestListIsSortedAndSane(t *testing.T) {
	list := wood.List()
	for i, s := range list {
		if i > 0 && list[i-1].Name >= s.Name {
			t.Fatalf("%s before %s", list[i-1].Name, s.Name)
		}
		if s.Density < 500 || s.Density > 900 || s.Tangential <= s.Radial || s.Latin == "" || s.Note == "" {
			t.Fatalf("%s: %+v", s.Name, s)
		}
		for _, v := range []float64{s.Tannin, s.Lactone, s.Vanillin} {
			if v < 0 || v > 1 {
				t.Fatalf("%s: relative figure %v", s.Name, v)
			}
		}
	}
}

func TestEveryCatalogueWoodIsKnown(t *testing.T) {
	for _, e := range cask.Catalogue() {
		s, err := wood.Named(e.Wood)
		if err != nil {
			t.Fatalf("%s: %v", e.Name, err)
		}
		if !s.Tight {
			t.Fatalf("%s is made of a leaky wood", e.Name)
		}
	}
}

func TestNamed(t *testing.T) {
	s, err := wood.Named("Quercus Alba")
	if err != nil || s.Name != "american white" || !s.Sawn {
		t.Fatalf("got %+v %v", s, err)
	}
	if s, _ := wood.Named(" FRENCH SESSILE "); s.Sawn {
		t.Fatal("French oak must be split")
	}
	if s, _ := wood.Named("red"); s.Tight {
		t.Fatal("red oak leaks")
	}
	_, err = wood.Named("teak")
	if err == nil || !strings.Contains(err.Error(), "american white, chestnut") {
		t.Fatalf("got %v", err)
	}
}

func TestShrink(t *testing.T) {
	s, _ := wood.Named("american white")
	near(t, s.Shrink(0.28, 0), 0.105, 1e-12, "fibre saturation to oven dry")
	near(t, s.Shrink(0.8, 0.28), 0, 1e-12, "free water leaves no shrinkage")
	near(t, s.Shrink(0.18, 0.12), 0.105*0.06/0.28, 1e-12, "a dry store")
	near(t, s.Shrink(0.12, 0.18), -0.105*0.06/0.28, 1e-12, "swelling is negative shrinkage")
}

func TestSeason(t *testing.T) {
	s, err := wood.Season(0.0254, 0.7, 0.15, 0)
	if err != nil {
		t.Fatal(err)
	}
	near(t, s.Moisture, 0.7, 1e-12, "green")
	near(t, s.Leached, 0, 1e-12, "nothing washed out")
	s, _ = wood.Season(0.0254, 0.7, 0.15, 18)
	if s.Moisture > 0.17 || s.Moisture < 0.15 {
		t.Fatalf("an inch stave after eighteen months: %v", s.Moisture)
	}
	near(t, s.Leached, 0.5, 1e-12, "half the tannin in eighteen months")
	thick, _ := wood.Season(0.04, 0.7, 0.15, 12)
	thin, _ := wood.Season(0.022, 0.7, 0.15, 12)
	if thick.Moisture <= thin.Moisture {
		t.Fatal("thick staves dry slower")
	}
}

func TestSeasonRefusesNonsense(t *testing.T) {
	cases := []struct {
		th, g, w, m float64
		want        string
	}{
		{0, 0.7, 0.15, 6, "not a stave"},
		{0.2, 0.7, 0.15, 6, "not a stave"},
		{0.027, 0.1, 0.15, 6, "wetter"},
		{0.027, 0.7, 0.4, 6, "wetter"},
		{0.027, 0.7, 0.15, -1, "negative"},
	}
	for _, c := range cases {
		_, err := wood.Season(c.th, c.g, c.w, c.m)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%+v: got %v", c, err)
		}
	}
}

func TestReady(t *testing.T) {
	m := wood.Ready(0.0254, 0.7, 0.15)
	if m < 11 || m > 13 {
		t.Fatalf("an inch stave is ready in about a year, got %v months", m)
	}
	s, _ := wood.Season(0.0254, 0.7, 0.15, m)
	near(t, s.Moisture, 0.17, 1e-9, "two points off")
	if wood.Ready(0.0254, 0.16, 0.15) != 0 {
		t.Fatal("already ready")
	}
	if wood.Ready(0.05, 0.7, 0.15) < 3.5*m {
		t.Fatal("twice the thickness takes four times as long")
	}
}
