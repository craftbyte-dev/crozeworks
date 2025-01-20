package cask_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cask"
)

func near(t *testing.T, got, want, tol float64, what string) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("%s: got %v, want %v (within %v)", what, got, want, tol)
	}
}

// barrel is an American standard barrel measured inside.
func barrel(s cask.Shape) cask.Cask {
	return cask.Cask{Name: "barrel", Length: 0.83, Bilge: 0.58, Head: 0.50, Shape: s}
}

func TestShapeNames(t *testing.T) {
	for _, s := range cask.Shapes() {
		got, err := cask.ShapeNamed(strings.ToUpper(s.String()))
		if err != nil || got != s {
			t.Fatalf("%v: %v %v", s, got, err)
		}
	}
	cases := map[string]cask.Shape{"1": cask.Spheroid, "second": cask.Spindle, "3": cask.Paraboloid,
		"frustums": cask.Cone, "circular": cask.Arc, "parabolic spindle": cask.Spindle}
	for in, want := range cases {
		if got, err := cask.ShapeNamed(in); err != nil || got != want {
			t.Fatalf("%q: %v %v", in, got, err)
		}
	}
	if _, err := cask.ShapeNamed("pear"); err == nil {
		t.Fatal("pear accepted")
	}
	if cask.Shape(9).String() != "Shape(9)" {
		t.Fatal("unknown shape name")
	}
}

func TestRadiusMeetsTheMeasures(t *testing.T) {
	for _, s := range cask.Shapes() {
		c := barrel(s)
		near(t, c.Radius(0), 0.29, 1e-12, s.String()+" bilge")
		near(t, c.Radius(c.Length/2), 0.25, 1e-12, s.String()+" head")
		near(t, c.Radius(-c.Length/2), 0.25, 1e-12, s.String()+" other head")
		if c.Radius(c.Length) != 0 {
			t.Fatalf("%v: radius beyond the head", s)
		}
	}
}

func TestRadiusNarrowsTowardsTheHeads(t *testing.T) {
	for _, s := range cask.Shapes() {
		c := barrel(s)
		prev := c.Radius(0)
		for z := 0.01; z <= c.Length/2; z += 0.01 {
			r := c.Radius(z)
			if r > prev+1e-12 {
				t.Fatalf("%v widens at %v", s, z)
			}
			if math.Abs(r-c.Radius(-z)) > 1e-12 {
				t.Fatalf("%v is not symmetric at %v", s, z)
			}
			prev = r
		}
	}
}

func TestShapesOrderFromFullToFlat(t *testing.T) {
	z := 0.2
	order := []cask.Shape{cask.Spheroid, cask.Spindle, cask.Paraboloid, cask.Cone}
	for i := 1; i < len(order); i++ {
		a, b := barrel(order[i-1]).Radius(z), barrel(order[i]).Radius(z)
		if a < b {
			t.Fatalf("%v should be fuller than %v at the quarter: %v < %v", order[i-1], order[i], a, b)
		}
	}
}

func TestCylinder(t *testing.T) {
	for _, s := range cask.Shapes() {
		c := cask.Cask{Length: 1, Bilge: 0.6, Head: 0.6, Shape: s}
		near(t, c.Radius(0.3), 0.3, 1e-12, s.String())
		if !math.IsInf(c.Bow(), 1) {
			t.Fatalf("%v: a cylinder has no bow", s)
		}
	}
}

func TestBow(t *testing.T) {
	arc := barrel(cask.Arc)
	h, half := 0.04, 0.415
	near(t, arc.Bow(), (h*h+half*half)/(2*h), 1e-12, "arc")
	// the spindle bends the same staves a little harder at the bilge than an arc
	if barrel(cask.Spindle).Bow() >= arc.Bow() {
		t.Fatal("spindle should be sharper at the bilge")
	}
	if barrel(cask.Spheroid).Bow() <= 0 || math.IsInf(barrel(cask.Spheroid).Bow(), 0) {
		t.Fatal("spheroid bow")
	}
	if !math.IsInf(barrel(cask.Cone).Bow(), 1) || !math.IsInf(barrel(cask.Paraboloid).Bow(), 1) {
		t.Fatal("cone and paraboloid kink at the bilge")
	}
}

func TestValidate(t *testing.T) {
	if err := barrel(cask.Arc).Validate(); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		c    cask.Cask
		want string
	}{
		{cask.Cask{Bilge: 0.6, Head: 0.5}, "needs a length"},
		{cask.Cask{Length: 0.8, Head: 0.5}, "needs a bilge"},
		{cask.Cask{Length: 0.8, Bilge: 0.5}, "needs a head"},
		{cask.Cask{Length: 0.8, Bilge: 0.5, Head: 0.6}, "wider than the bilge"},
		{cask.Cask{Length: 0.8, Bilge: 0.9, Head: 0.5}, "more bow"},
		{cask.Cask{Length: 3, Bilge: 0.6, Head: 0.5}, "proportion"},
		{cask.Cask{Length: 0.8, Bilge: 0.6, Head: 0.5, Shape: 7}, "unknown shape"},
		{cask.Cask{Length: math.NaN(), Bilge: 0.6, Head: 0.5}, "needs a length"},
	}
	for _, c := range cases {
		err := c.c.Validate()
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%+v: want %q, got %v", c.c, c.want, err)
		}
	}
}
