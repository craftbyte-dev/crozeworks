package stave_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cask"
	"github.com/craftbyte-dev/crozeworks/stave"
)

func TestLengthOfACylinderIsStraight(t *testing.T) {
	c := cask.Cask{Length: 0.8, Bilge: 0.5, Head: 0.5, Shape: cask.Arc}
	near(t, stave.Length(c, 0.025, 0.03), 0.86, 1e-9, "straight")
}

func TestLengthFollowsTheBow(t *testing.T) {
	c := barrel()
	l := stave.Length(c, 0.027, 0.0295)
	if l <= c.Length+0.059 || l > c.Length+0.059+0.02 {
		t.Fatalf("stave length %v", l)
	}
	// a cone's stave runs as two straight lines
	cone := c
	cone.Shape = cask.Cone
	want := 2*math.Hypot(c.Length/2, stave.Rise(c)) + 0.059
	near(t, stave.Length(cone, 0.027, 0.0295), want, 1e-9, "cone")
}

func TestRise(t *testing.T) {
	near(t, stave.Rise(barrel()), 0.0405, 1e-12, "rise")
}

func TestCurvature(t *testing.T) {
	c := barrel()
	near(t, stave.Curvature(c), c.Bow(), 0, "arc")
	cone := c
	cone.Shape = cask.Cone
	near(t, stave.Curvature(cone), c.Bow(), 1e-12, "a cone takes the arc's bend")
	cyl := cask.Cask{Length: 0.8, Bilge: 0.5, Head: 0.5, Shape: cask.Cone}
	if !math.IsInf(stave.Curvature(cyl), 1) || stave.Strain(cyl, 0.03) != 0 {
		t.Fatal("a cylinder's staves stay straight")
	}
}

func TestStrainAndGrades(t *testing.T) {
	b := barrel()
	s := stave.Strain(b, 0.027)
	near(t, s, 0.0063, 0.0003, "a barrel's staves stretch about 0.6 percent")
	if stave.Rate(s) != stave.Easy {
		t.Fatalf("a barrel is %v", stave.Rate(s))
	}
	firkin, _ := cask.Named("firkin")
	fs := stave.Strain(firkin.Cask, firkin.Stave)
	if stave.Rate(fs) == stave.Easy {
		t.Fatalf("a firkin's sharp bow should be harder: %v", fs)
	}
	if stave.Strain(b, 0.04) <= s {
		t.Fatal("thicker staves stretch more")
	}
	cases := map[float64]stave.Grade{0.005: stave.Easy, 0.01: stave.Firm, 0.02: stave.Hard}
	for strain, want := range cases {
		if got := stave.Rate(strain); got != want {
			t.Fatalf("Rate(%v) = %v", strain, got)
		}
	}
	for _, g := range []stave.Grade{stave.Easy, stave.Firm, stave.Hard} {
		if g.String() == "" || g.Advice() == "" {
			t.Fatal("grade words")
		}
	}
}

func TestThickestFor(t *testing.T) {
	b := barrel()
	for _, g := range []stave.Grade{stave.Easy, stave.Firm} {
		th, err := stave.ThickestFor(b, g)
		if err != nil {
			t.Fatal(err)
		}
		if stave.Rate(stave.Strain(b, th*0.999)) != g {
			t.Fatalf("%v: %v is not the limit", g, th)
		}
		if stave.Rate(stave.Strain(b, th*1.001)) == g {
			t.Fatalf("%v: %v is not the limit", g, th)
		}
	}
	if _, err := stave.ThickestFor(b, stave.Hard); err == nil {
		t.Fatal("hard has no limit")
	}
	cyl := cask.Cask{Length: 0.8, Bilge: 0.5, Head: 0.5, Shape: cask.Arc}
	if th, _ := stave.ThickestFor(cyl, stave.Easy); !math.IsInf(th, 1) {
		t.Fatal("a cylinder takes any stave")
	}
}

func TestOak(t *testing.T) {
	cyl := cask.Cask{Length: 1, Bilge: 0.5, Head: 0.5, Shape: cask.Arc}
	ring := math.Pi * (0.275*0.275 - 0.25*0.25)
	near(t, stave.Oak(cyl, 0.025, 0.05), ring*1.1, 1e-9, "a cylinder's shell")
	b := barrel()
	v := stave.Oak(b, 0.027, 0.0295)
	// about 50 litres of oak in a barrel's staves, near 35 kg of seasoned white oak
	if v < 0.04 || v > 0.06 {
		t.Fatalf("oak %v m3", v)
	}
}
