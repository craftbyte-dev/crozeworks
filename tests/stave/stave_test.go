package stave_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cask"
	"github.com/craftbyte-dev/crozeworks/stave"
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

func TestRingsAndTaper(t *testing.T) {
	c := barrel()
	b, h := stave.Rings(c, 0.027)
	near(t, b, math.Pi*0.634, 1e-12, "bilge ring")
	near(t, h, math.Pi*0.553, 1e-12, "head ring")
	near(t, stave.Taper(c, 0.027), 0.553/0.634, 1e-12, "taper")
}

func TestBevel(t *testing.T) {
	near(t, stave.Bevel(32), 84.375, 1e-12, "32 staves")
	near(t, stave.Bevel(4), 45, 1e-12, "square")
	if stave.Bevel(2) != 0 {
		t.Fatal("two staves make no ring")
	}
}

func TestEvenStavesCloseTheRing(t *testing.T) {
	c := barrel()
	p, err := stave.Even(c, 32, 0.027)
	if err != nil {
		t.Fatal(err)
	}
	if p.Count() != 32 {
		t.Fatalf("got %d", p.Count())
	}
	ring, _ := stave.Rings(c, 0.027)
	// chords fall a hair short of the arc they span
	if p.Covered() > ring || p.Covered() < ring*0.995 {
		t.Fatalf("covered %v of %v", p.Covered(), ring)
	}
	near(t, p.Staves[0].Bilge, 0.0622, 0.0002, "about 62 mm at the bilge")
	near(t, p.Staves[0].Head/p.Staves[0].Bilge, stave.Taper(c, 0.027), 1e-9, "head in proportion")
	near(t, p.Narrowest(), p.Widest(), 1e-12, "all alike")
}

func TestEvenRefusesNonsense(t *testing.T) {
	c := barrel()
	cases := []struct {
		n     int
		thick float64
		want  string
	}{{4, 0.027, "not a cask"}, {200, 0.027, "not a cask"}, {32, 0, "does not suit"}, {32, 0.2, "does not suit"}}
	for _, k := range cases {
		_, err := stave.Even(c, k.n, k.thick)
		if err == nil || !strings.Contains(err.Error(), k.want) {
			t.Fatalf("%+v: got %v", k, err)
		}
	}
	if _, err := stave.Even(cask.Cask{}, 32, 0.027); err == nil {
		t.Fatal("no cask accepted")
	}
}

func TestFitCutsTheClosingStave(t *testing.T) {
	c := barrel()
	ring, _ := stave.Rings(c, 0.027)
	widths := make([]float64, 40)
	for i := range widths {
		widths[i] = 0.05 + 0.03*float64(i%4)/3 // 50, 60, 70 and 80 mm in turn
	}
	p, err := stave.Fit(c, widths, 0.027, 0.03)
	if err != nil {
		t.Fatal(err)
	}
	near(t, p.Covered(), ring, 1e-9, "the ring closes exactly")
	last := p.Staves[p.Count()-1]
	if !last.Cut || last.Bilge < 0.03 {
		t.Fatalf("closing stave %+v", last)
	}
	for _, s := range p.Staves[:p.Count()-1] {
		if s.Cut {
			t.Fatal("only the last stave is cut")
		}
	}
	if p.Count()+len(p.Spare) < 40 {
		t.Fatalf("staves went missing: %d used, %d spare", p.Count(), len(p.Spare))
	}
}

func TestFitAvoidsASliverOfAStave(t *testing.T) {
	c := barrel()
	ring, _ := stave.Rings(c, 0.027)
	// 27 staves of 73.3 mm leave a gap of under 20 mm for the 28th
	widths := make([]float64, 30)
	for i := range widths {
		widths[i] = 0.0733
	}
	gap := ring - 27*0.0733
	if gap <= 0 || gap >= 0.02 {
		t.Fatalf("test setup: gap %v", gap)
	}
	p, err := stave.Fit(c, widths, 0.027, 0.03)
	if err != nil {
		t.Fatal(err)
	}
	last := p.Staves[p.Count()-1]
	near(t, last.Bilge, 0.0733+gap, 1e-9, "the stave before is cut instead")
	if p.Count() != 27 {
		t.Fatalf("got %d staves", p.Count())
	}
	near(t, p.Covered(), ring, 1e-9, "closes")
}

func TestFitShortOfStaves(t *testing.T) {
	_, err := stave.Fit(barrel(), []float64{0.07, 0.07}, 0.027, 0.03)
	if err == nil || !strings.Contains(err.Error(), "short") {
		t.Fatalf("got %v", err)
	}
	_, err = stave.Fit(barrel(), []float64{0.07, 0}, 0.027, 0.03)
	if err == nil || !strings.Contains(err.Error(), "stave 2 has no width") {
		t.Fatalf("got %v", err)
	}
	if _, err := stave.Fit(barrel(), []float64{0.07}, 0, 0.03); err == nil {
		t.Fatal("no thickness accepted")
	}
}
