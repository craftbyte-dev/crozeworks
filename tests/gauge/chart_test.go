package gauge_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cask"
	"github.com/craftbyte-dev/crozeworks/gauge"
)

func TestWetForInvertsContents(t *testing.T) {
	c := barrel()
	for _, p := range []gauge.Position{gauge.OnSide, gauge.OnHead} {
		for _, v := range []float64{0, 10, 55.5, 100, 180, c.Volume()} {
			wet, err := gauge.WetFor(c, p, v)
			if err != nil {
				t.Fatal(err)
			}
			back, err := gauge.Contents(c, p, wet)
			if err != nil {
				t.Fatal(err)
			}
			near(t, back, v, 0.15, p.String())
		}
	}
}

func TestWetForRefusesTooMuch(t *testing.T) {
	c := barrel()
	for _, v := range []float64{-1, 260} {
		if _, err := gauge.WetFor(c, gauge.OnSide, v); err == nil || !strings.Contains(err.Error(), "does not fit") {
			t.Fatalf("%v: got %v", v, err)
		}
	}
	if _, err := gauge.WetFor(cask.Cask{}, gauge.OnSide, 1); err == nil {
		t.Fatal("no cask accepted")
	}
}

func TestFillTo(t *testing.T) {
	c := barrel()
	wet, err := gauge.FillTo(c, gauge.OnSide, 0.02)
	if err != nil {
		t.Fatal(err)
	}
	v, _ := gauge.Lying(c, wet)
	near(t, v, 0.98*c.Volume(), 0.2, "two percent ullage")
	// the last two percent of a lying cask sits in the top few centimetres
	if c.Bilge-wet > 0.06 {
		t.Fatalf("left %v m of headroom", c.Bilge-wet)
	}
	for _, u := range []float64{-0.1, 1} {
		if _, err := gauge.FillTo(c, gauge.OnSide, u); err == nil {
			t.Fatalf("ullage %v accepted", u)
		}
	}
}

func TestByDepth(t *testing.T) {
	c := barrel()
	lines, err := gauge.ByDepth(c, gauge.OnSide, 0.05)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 13 {
		t.Fatalf("got %d lines for 580 mm at 50 mm", len(lines))
	}
	if lines[0].Contents != 0 || lines[len(lines)-1].Wet != c.Bilge {
		t.Fatalf("chart runs from empty to full: %+v %+v", lines[0], lines[len(lines)-1])
	}
	for i := 1; i < len(lines); i++ {
		if lines[i].Contents <= lines[i-1].Contents {
			t.Fatalf("chart falls at line %d", i)
		}
	}
	for _, step := range []float64{0, -0.01, 0.0001} {
		if _, err := gauge.ByDepth(c, gauge.OnSide, step); err == nil {
			t.Fatalf("step %v accepted", step)
		}
	}
	if _, err := gauge.ByDepth(cask.Cask{}, gauge.OnSide, 0.01); err == nil {
		t.Fatal("no cask accepted")
	}
}

func TestByVolume(t *testing.T) {
	c := barrel()
	lines, err := gauge.ByVolume(c, gauge.OnHead, 20)
	if err != nil {
		t.Fatal(err)
	}
	if lines[1].Contents != 20 || lines[len(lines)-1].Wet != c.Length {
		t.Fatalf("lines %+v", lines)
	}
	// on its head the steps of depth are widest at the narrow heads and closest at the bilge
	first := lines[1].Wet - lines[0].Wet
	mid := lines[6].Wet - lines[5].Wet
	if mid >= first {
		t.Fatalf("20 litres at the bilge (%v m) should take less depth than at the head (%v m)", mid, first)
	}
	if _, err := gauge.ByVolume(c, gauge.OnHead, 0.01); err == nil {
		t.Fatal("tiny step accepted")
	}
	if _, err := gauge.ByVolume(cask.Cask{}, gauge.OnHead, 10); err == nil {
		t.Fatal("no cask accepted")
	}
}
