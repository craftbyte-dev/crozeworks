package gauge_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cask"
	"github.com/craftbyte-dev/crozeworks/gauge"
)

func near(t *testing.T, got, want, tol float64, what string) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("%s: got %v, want %v (within %v)", what, got, want, tol)
	}
}

func barrel() cask.Cask {
	e, err := cask.Named("barrel")
	if err != nil {
		panic(err)
	}
	return e.Cask
}

func TestSegment(t *testing.T) {
	near(t, gauge.Segment(1, 1), math.Pi/2, 1e-12, "half")
	near(t, gauge.Segment(1, 2), math.Pi, 1e-12, "full")
	near(t, gauge.Segment(1, 3), math.Pi, 1e-12, "over full")
	near(t, gauge.Segment(1, 0), 0, 0, "empty")
	near(t, gauge.Segment(1, -1), 0, 0, "below")
	near(t, gauge.Segment(0, 1), 0, 0, "no circle")
	near(t, gauge.Segment(1, 0.5)+gauge.Segment(1, 1.5), math.Pi, 1e-12, "complements")
}

func TestLyingFullHalfAndEmpty(t *testing.T) {
	for _, s := range cask.Shapes() {
		c := barrel()
		c.Shape = s
		full, err := gauge.Lying(c, c.Bilge)
		if err != nil {
			t.Fatal(err)
		}
		near(t, full, c.Volume(), c.Volume()*5e-4, s.String()+" full")
		half, err := gauge.Lying(c, c.Bilge/2)
		if err != nil {
			t.Fatal(err)
		}
		// at the axis every slice is exactly half full
		near(t, half, c.Volume()/2, c.Volume()*5e-4, s.String()+" half")
		empty, _ := gauge.Lying(c, 0)
		near(t, empty, 0, 0, "empty")
	}
}

func TestLyingRisesWithTheDip(t *testing.T) {
	c := barrel()
	prev := -1.0
	for wet := 0.0; wet <= c.Bilge; wet += 0.01 {
		v, err := gauge.Lying(c, wet)
		if err != nil {
			t.Fatal(err)
		}
		if v <= prev {
			t.Fatalf("contents fell at %v", wet)
		}
		prev = v
	}
}

func TestLowDipsHoldLessThanACylinderWould(t *testing.T) {
	// near the bottom, the heads stand above the level and the slices there stay dry
	c := barrel()
	low, _ := gauge.Lying(c, 0.05)
	cyl := gauge.Segment(c.Bilge/2, 0.05) * c.Length * 1000
	if low >= cyl {
		t.Fatalf("got %v, cylinder %v", low, cyl)
	}
	if lowest := c.Bilge/2 - c.Head/2; lowest <= 0 {
		t.Fatal("the barrel has no bow")
	}
}

func TestLyingRefusesBadDips(t *testing.T) {
	c := barrel()
	cases := map[float64]string{-0.01: "negative", 0.7: "more than the cask", math.NaN(): "negative"}
	for dip, want := range cases {
		_, err := gauge.Lying(c, dip)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%v: want %q, got %v", dip, want, err)
		}
	}
	if _, err := gauge.Lying(cask.Cask{}, 0.1); err == nil {
		t.Fatal("no cask accepted")
	}
}

func TestFromDry(t *testing.T) {
	c := barrel()
	wet, err := gauge.FromDry(c, 0.18)
	if err != nil {
		t.Fatal(err)
	}
	near(t, wet, 0.40, 1e-9, "wet")
	if _, err := gauge.FromDry(c, 0.9); err == nil {
		t.Fatal("dry dip deeper than the cask accepted")
	}
	if _, err := gauge.FromDry(c, -0.1); err == nil {
		t.Fatal("negative dry dip accepted")
	}
}

func TestASliverIsNeverBelowEmpty(t *testing.T) {
	for _, y := range []float64{1e-18, 5.551115123125783e-16, 1e-12, 1e-9} {
		if a := gauge.Segment(0.29, y); a < 0 {
			t.Fatalf("Segment(0.29, %v) = %v", y, a)
		}
	}
	c := barrel()
	c.Shape = cask.Spindle
	v, err := gauge.Lying(c, 5.551115123125783e-16)
	if err != nil || v < 0 {
		t.Fatalf("got %v %v", v, err)
	}
}
