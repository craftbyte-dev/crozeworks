package cask

import (
	"fmt"
	"math"
)

// steps is how many slices numerical integration cuts a cask into; Simpson's rule on
// that many is exact to well under a millilitre for any cask.
const steps = 400

// Volume is the cask's whole inside volume, litres. The four gaugers' varieties have
// closed forms; the arc is integrated.
func (c Cask) Volume() float64 {
	D, d, L := c.Bilge, c.Head, c.Length
	var m3 float64
	switch c.Shape {
	case Spheroid:
		// also Kepler's barrel rule: a sixth of the length times the head areas and four
		// times the bilge area
		m3 = math.Pi * L / 12 * (2*D*D + d*d)
	case Spindle:
		m3 = math.Pi * L / 60 * (8*D*D + 4*D*d + 3*d*d)
	case Paraboloid:
		m3 = math.Pi * L / 8 * (D*D + d*d)
	case Cone:
		m3 = math.Pi * L / 12 * (D*D + D*d + d*d)
	default:
		return c.Integrated()
	}
	return m3 * 1000
}

// Integrated is the cask's inside volume found by Simpson's rule over its profile,
// litres, whatever its shape.
func (c Cask) Integrated() float64 {
	return simpson(func(z float64) float64 {
		r := c.Radius(z)
		return math.Pi * r * r
	}, -c.Length/2, c.Length/2) * 1000
}

// MeanDiameter is the diameter of the cylinder of the cask's length that holds as much,
// metres: the gauger's mean diameter.
func (c Cask) MeanDiameter() float64 {
	return math.Sqrt(c.Volume() / 1000 * 4 / (math.Pi * c.Length))
}

// MeanFactor is how far the mean diameter lies from the head towards the bilge, from 0
// to 1. The old rules added a fixed share of the difference by variety; this is that
// share for this cask.
func (c Cask) MeanFactor() float64 {
	if c.Bilge == c.Head {
		return 1
	}
	return (c.MeanDiameter() - c.Head) / (c.Bilge - c.Head)
}

// Surface is the inside area the spirit can wet: the curved side and the two heads, m2.
// It sets how fast a cask breathes for its size.
func (c Cask) Surface() float64 {
	const dz = 1e-6
	side := simpson(func(z float64) float64 {
		a, b := z-dz, z+dz
		half := c.Length / 2
		if a < -half {
			a = -half
		}
		if b > half {
			b = half
		}
		slope := (c.Radius(b) - c.Radius(a)) / (b - a)
		return 2 * math.Pi * c.Radius(z) * math.Sqrt(1+slope*slope)
	}, -c.Length/2, c.Length/2)
	r := c.Head / 2
	return side + 2*math.Pi*r*r
}

// SurfaceRatio is the wetted surface for each litre held, cm2 a litre. A quarter cask
// has about half again a barrel's.
func (c Cask) SurfaceRatio() float64 { return c.Surface() * 1e4 / c.Volume() }

// Outside is a cask measured from outside, as it is in a warehouse: what a gauger has
// before working back to the inside.
type Outside struct {
	Length float64 // over the chimes
	Bilge  float64 // over the staves at the bung
	Head   float64 // over the staves at the chime
	Stave  float64 // stave thickness
	HeadT  float64 // head thickness
	Chime  float64 // from the stave end to the outer face of the head
}

// Inside works out the inside of a cask from its outside measures.
func (o Outside) Inside(shape Shape) (Cask, error) {
	c := Cask{
		Length: o.Length - 2*(o.Chime+o.HeadT),
		Bilge:  o.Bilge - 2*o.Stave,
		Head:   o.Head - 2*o.Stave,
		Shape:  shape,
	}
	if o.Stave <= 0 || o.HeadT <= 0 || o.Chime < 0 {
		return Cask{}, fmt.Errorf("give the stave and head thicknesses and the chime depth")
	}
	if err := c.Validate(); err != nil {
		return Cask{}, fmt.Errorf("the inside left by those measures is no cask: %w", err)
	}
	return c, nil
}

// simpson integrates f from a to b by Simpson's rule on steps slices.
func simpson(f func(float64) float64, a, b float64) float64 {
	h := (b - a) / steps
	sum := f(a) + f(b)
	for i := 1; i < steps; i++ {
		w := 2.0
		if i%2 == 1 {
			w = 4
		}
		sum += w * f(a+float64(i)*h)
	}
	return sum * h / 3
}
