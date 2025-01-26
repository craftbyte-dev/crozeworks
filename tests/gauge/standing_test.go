package gauge_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cask"
	"github.com/craftbyte-dev/crozeworks/gauge"
)

func TestPositionNames(t *testing.T) {
	cases := map[string]gauge.Position{"": gauge.OnSide, "Lying": gauge.OnSide, "bung up": gauge.OnSide,
		"rack": gauge.OnSide, "head": gauge.OnHead, "PALLET": gauge.OnHead, "upright": gauge.OnHead}
	for in, want := range cases {
		got, err := gauge.PositionNamed(in)
		if err != nil || got != want {
			t.Fatalf("%q: %v %v", in, got, err)
		}
	}
	if _, err := gauge.PositionNamed("hanging"); err == nil {
		t.Fatal("hanging accepted")
	}
	if gauge.OnHead.String() != "on its head" || gauge.OnSide.String() != "on its side" {
		t.Fatal("names")
	}
}

func TestStandingFullHalfAndEmpty(t *testing.T) {
	c := barrel()
	full, err := gauge.Standing(c, c.Length)
	if err != nil {
		t.Fatal(err)
	}
	near(t, full, c.Volume(), 1e-6*c.Volume(), "full")
	half, _ := gauge.Standing(c, c.Length/2)
	near(t, half, c.Volume()/2, 1e-6*c.Volume(), "half way up is half full")
	empty, _ := gauge.Standing(c, 0)
	near(t, empty, 0, 0, "empty")
	if _, err := gauge.Standing(c, c.Length+0.01); err == nil || !strings.Contains(err.Error(), "more than") {
		t.Fatalf("got %v", err)
	}
}

func TestStandingFillsFasterNearTheBilge(t *testing.T) {
	c := barrel()
	low, _ := gauge.Standing(c, 0.1)
	mid1, _ := gauge.Standing(c, c.Length/2-0.05)
	mid2, _ := gauge.Standing(c, c.Length/2+0.05)
	if mid2-mid1 <= low {
		t.Fatalf("10 cm at the bilge (%v) should hold more than 10 cm at the head (%v)", mid2-mid1, low)
	}
}

func TestStandingCylinder(t *testing.T) {
	c := cask.Cask{Length: 1, Bilge: 0.5, Head: 0.5, Shape: cask.Cone}
	v, err := gauge.Standing(c, 0.3)
	if err != nil {
		t.Fatal(err)
	}
	near(t, v, 3.14159265*0.0625*0.3*1000, 1e-3, "cylinder")
}

func TestDepthAndContents(t *testing.T) {
	c := barrel()
	if gauge.Depth(c, gauge.OnSide) != c.Bilge || gauge.Depth(c, gauge.OnHead) != c.Length {
		t.Fatal("depths")
	}
	a, _ := gauge.Contents(c, gauge.OnSide, 0.3)
	b, _ := gauge.Lying(c, 0.3)
	s, _ := gauge.Contents(c, gauge.OnHead, 0.3)
	u, _ := gauge.Standing(c, 0.3)
	if a != b || s != u {
		t.Fatal("contents dispatches by position")
	}
}

func TestDip(t *testing.T) {
	c := barrel()
	g, err := gauge.Dip(c, gauge.OnSide, c.Bilge)
	if err != nil {
		t.Fatal(err)
	}
	near(t, g.Full, 1, 1e-3, "full")
	near(t, g.Contents+g.Ullage, c.Volume(), 1e-9, "parts add up")
	if g.Contents > c.Volume() {
		t.Fatal("contents over the cask")
	}
	g, _ = gauge.Dip(c, gauge.OnHead, c.Length/4)
	if g.Full <= 0.15 || g.Full >= 0.25 {
		t.Fatalf("a quarter of the way up the narrow end is a little under a quarter full: %v", g.Full)
	}
	if _, err := gauge.Dip(c, gauge.OnHead, -1); err == nil {
		t.Fatal("negative dip accepted")
	}
}
