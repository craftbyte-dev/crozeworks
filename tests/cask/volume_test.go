package cask_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cask"
)

func TestFormulasAgreeWithIntegration(t *testing.T) {
	for _, s := range cask.Shapes() {
		c := barrel(s)
		v := c.Volume()
		near(t, c.Integrated(), v, v*1e-4, s.String())
	}
}

func TestBarrelHoldsAboutTwoHundredLitres(t *testing.T) {
	near(t, barrel(cask.Spheroid).Volume(), 200.5, 0.2, "spheroid")
	for _, s := range cask.Shapes() {
		v := barrel(s).Volume()
		if v < 185 || v > 205 {
			t.Fatalf("%v barrel holds %v litres", s, v)
		}
	}
}

func TestVolumesOrderByFullness(t *testing.T) {
	sph, arc, spi := barrel(cask.Spheroid).Volume(), barrel(cask.Arc).Volume(), barrel(cask.Spindle).Volume()
	par, con := barrel(cask.Paraboloid).Volume(), barrel(cask.Cone).Volume()
	if !(sph > arc && arc > spi && spi > par && par > con) {
		t.Fatalf("got %v %v %v %v %v", sph, arc, spi, par, con)
	}
}

func TestCylinderVolume(t *testing.T) {
	c := cask.Cask{Length: 1, Bilge: 0.5, Head: 0.5, Shape: cask.Spindle}
	near(t, c.Volume(), math.Pi*0.0625*1000, 1e-9, "cylinder")
	near(t, c.MeanFactor(), 1, 1e-12, "factor")
	near(t, c.MeanDiameter(), 0.5, 1e-9, "mean")
}

func TestMeanFactorFallsWithFullness(t *testing.T) {
	// the old gauging rules added about seven tenths of the difference to the head for the
	// fullest casks and about a half for the flattest
	sph := barrel(cask.Spheroid).MeanFactor()
	con := barrel(cask.Cone).MeanFactor()
	if sph < 0.65 || sph > 0.72 || con < 0.5 || con > 0.56 || con >= sph {
		t.Fatalf("spheroid %v cone %v", sph, con)
	}
}

func TestSurface(t *testing.T) {
	cyl := cask.Cask{Length: 1, Bilge: 0.5, Head: 0.5, Shape: cask.Cone}
	near(t, cyl.Surface(), math.Pi*0.5*1+2*math.Pi*0.0625, 1e-6, "cylinder")
	cone := cask.Cask{Length: 1, Bilge: 0.6, Head: 0.4, Shape: cask.Cone}
	slant := math.Sqrt(0.5*0.5 + 0.1*0.1)
	want := 2*math.Pi*(0.3+0.2)*slant + 2*math.Pi*0.04
	near(t, cone.Surface(), want, 1e-4, "cone")
	s := barrel(cask.Arc).Surface()
	if s < 1.6 || s > 1.9 {
		t.Fatalf("barrel surface %v m2", s)
	}
}

func TestSmallCasksHaveMoreSurfaceForTheirSize(t *testing.T) {
	quarter := cask.Cask{Length: 0.56, Bilge: 0.42, Head: 0.36, Shape: cask.Arc}
	b := barrel(cask.Arc)
	if quarter.SurfaceRatio() < 1.3*b.SurfaceRatio() {
		t.Fatalf("quarter %v barrel %v cm2/l", quarter.SurfaceRatio(), b.SurfaceRatio())
	}
}

func TestInsideFromOutside(t *testing.T) {
	o := cask.Outside{Length: 0.889, Bilge: 0.635, Head: 0.556, Stave: 0.027, HeadT: 0.0275, Chime: 0.002}
	c, err := o.Inside(cask.Arc)
	if err != nil {
		t.Fatal(err)
	}
	near(t, c.Length, 0.83, 1e-9, "length")
	near(t, c.Bilge, 0.581, 1e-9, "bilge")
	near(t, c.Head, 0.502, 1e-9, "head")
	if _, err := (cask.Outside{Length: 0.9, Bilge: 0.6, Head: 0.5}).Inside(cask.Arc); err == nil {
		t.Fatal("no thicknesses accepted")
	}
	thick := o
	thick.Stave = 0.3
	if _, err := thick.Inside(cask.Arc); err == nil || !strings.Contains(err.Error(), "no cask") {
		t.Fatalf("got %v", err)
	}
}
