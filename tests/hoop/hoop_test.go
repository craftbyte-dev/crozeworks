package hoop_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cask"
	"github.com/craftbyte-dev/crozeworks/hoop"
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

func TestOutsideFollowsTheStaves(t *testing.T) {
	c := barrel()
	near(t, hoop.Outside(c, 0.027, 0), 0.317, 1e-12, "bilge")
	near(t, hoop.Outside(c, 0.027, c.Length/2), 0.2765, 1e-12, "head")
	near(t, hoop.Outside(c, 0.027, -0.2), hoop.Outside(c, 0.027, 0.2), 1e-12, "symmetric")
	past := hoop.Outside(c, 0.027, c.Length/2+0.03)
	want := 0.2765 - hoop.Slope(c, c.Length/2)*0.03
	near(t, past, want, 1e-12, "the chime runs on straight")
	if past >= 0.2765 {
		t.Fatal("the chime narrows")
	}
}

func TestSlope(t *testing.T) {
	c := barrel()
	near(t, hoop.Slope(c, 0), 0, 1e-4, "flat at the bilge")
	if hoop.Slope(c, 0.4) <= hoop.Slope(c, 0.2) {
		t.Fatal("an arc slopes more towards the heads")
	}
	cone := c
	cone.Shape = cask.Cone
	near(t, hoop.Slope(cone, 0.2), (0.29-0.2495)/0.4145, 1e-6, "a cone slopes evenly")
	near(t, hoop.Slope(c, 5), hoop.Slope(c, c.Length/2), 1e-12, "beyond the head")
}

func TestStandardHoopsSitInOrder(t *testing.T) {
	c := barrel()
	hs := hoop.Standard(c, 0.03, 0.04, 0.0018)
	if len(hs) != 3 || hs[0].Name != "head" || hs[2].Name != "bilge" {
		t.Fatalf("got %+v", hs)
	}
	if !(hs[0].At > hs[1].At && hs[1].At > hs[2].At && hs[2].At > 0) {
		t.Fatalf("hoops out of order: %+v", hs)
	}
	if hs[0].At+hs[0].Width/2 > c.Length/2+0.03 {
		t.Fatal("head hoop hangs off the stave ends")
	}
	if hs[2].Width <= hs[0].Width {
		t.Fatal("bilge hoops are the widest")
	}
}

func TestCut(t *testing.T) {
	c := barrel()
	hs := hoop.Standard(c, 0.03, 0.04, 0.0018)
	set, err := hoop.Set(c, 0.027, hs, 0.05)
	if err != nil {
		t.Fatal(err)
	}
	for _, i := range set {
		if !(i.Wide > i.Inner && i.Inner > i.Narrow) {
			t.Fatalf("%s: edges %v %v %v", i.Name, i.Wide, i.Inner, i.Narrow)
		}
		near(t, i.Flare, math.Pi*(i.Wide-i.Narrow), 1e-12, "flare")
		near(t, i.Length, math.Pi*(i.Inner+0.0018)+0.05, 1e-12, "length")
	}
	if set[2].Flare >= set[0].Flare {
		t.Fatal("bilge hoops need little flare, head hoops the most")
	}
	near(t, hoop.Total(set), 2*(set[0].Length+set[1].Length+set[2].Length), 1e-12, "total")
	// about ten metres of hoop iron for a barrel
	if tot := hoop.Total(set); tot < 9 || tot > 12.5 {
		t.Fatalf("total iron %v m", tot)
	}
}

func TestCutRefusesNonsense(t *testing.T) {
	c := barrel()
	cases := []struct {
		h       hoop.Hoop
		overlap float64
		want    string
	}{
		{hoop.Hoop{Name: "stray", At: 2, Width: 0.04, Thickness: 0.002}, 0.05, "off the cask"},
		{hoop.Hoop{Name: "bare", At: 0.1}, 0.05, "needs a width"},
		{hoop.Hoop{Name: "x", At: 0.1, Width: 0.04, Thickness: 0.002}, -1, "overlap"},
	}
	for _, k := range cases {
		_, err := hoop.Cut(c, 0.027, k.h, k.overlap)
		if err == nil || !strings.Contains(err.Error(), k.want) {
			t.Fatalf("%+v: got %v", k, err)
		}
	}
	if _, err := hoop.Set(c, 0.027, []hoop.Hoop{{Name: "x", At: 0.1}}, 0); err == nil {
		t.Fatal("set passed a bad hoop")
	}
}
