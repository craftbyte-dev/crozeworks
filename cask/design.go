package cask

import (
	"fmt"
	"math"
)

// Proportions are a cask's shape apart from its size: its length and head diameter as
// shares of its bilge.
type Proportions struct {
	Length float64 // length over bilge
	Head   float64 // head over bilge
	Shape  Shape
}

// Of is a cask's proportions.
func Of(c Cask) Proportions {
	return Proportions{Length: c.Length / c.Bilge, Head: c.Head / c.Bilge, Shape: c.Shape}
}

// Validate refuses proportions no cooper would raise.
func (p Proportions) Validate() error {
	switch {
	case !(p.Length >= 0.5) || p.Length > 4:
		return fmt.Errorf("a length %.2f times the bilge is not a cask's proportion", p.Length)
	case !(p.Head >= 1/1.6) || p.Head > 1:
		return fmt.Errorf("a head %.2f times the bilge is not a cask's proportion", p.Head)
	}
	return nil
}

// Design works out the inside measures of a cask of these proportions that holds a
// volume, litres. Volume grows with the cube of the size, so the bilge is the cube root
// of the volume over a unit cask's.
func Design(litres float64, p Proportions) (Cask, error) {
	if err := p.Validate(); err != nil {
		return Cask{}, err
	}
	if !(litres >= 1) || litres > 5000 {
		return Cask{}, fmt.Errorf("a cask of %.1f litres: design 1 to 5000", litres)
	}
	unit := Cask{Length: p.Length, Bilge: 1, Head: p.Head, Shape: p.Shape}
	bilge := math.Cbrt(litres / unit.Volume())
	c := Cask{Name: "designed", Length: p.Length * bilge, Bilge: bilge, Head: p.Head * bilge, Shape: p.Shape}
	return c, c.Validate()
}

// Like designs a cask of a volume with the proportions of a standard size.
func Like(name string, litres float64) (Cask, error) {
	e, err := Named(name)
	if err != nil {
		return Cask{}, err
	}
	c, err := Design(litres, Of(e.Cask))
	if err != nil {
		return Cask{}, err
	}
	c.Name = fmt.Sprintf("%.0f litre %s", litres, e.Name)
	return c, nil
}

// Fit designs the largest cask of these proportions whose outside, over staves of a
// thickness and chimes of a length, fits within a space: a length and a height.
func Fit(p Proportions, length, height, stave, chime float64) (Cask, error) {
	if err := p.Validate(); err != nil {
		return Cask{}, err
	}
	if !(length > 0) || !(height > 0) || stave < 0 || chime < 0 {
		return Cask{}, fmt.Errorf("give the space's length and height, and the stave and chime")
	}
	// outside length L*b + 2 chime, outside bilge b + 2 stave
	b := math.Min((length-2*chime)/p.Length, height-2*stave)
	if b <= 0.1 {
		return Cask{}, fmt.Errorf("no cask of those proportions fits a %.0f by %.0f mm space", length*1000, height*1000)
	}
	c := Cask{Name: "fitted", Length: p.Length * b, Bilge: b, Head: p.Head * b, Shape: p.Shape}
	return c, c.Validate()
}
