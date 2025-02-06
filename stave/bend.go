package stave

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/crozeworks/cask"
)

// Length is a stave's length along its outside face: the curve of the cask's side from
// head to head, and the ends that run on past each head to make the chime, metres.
func Length(c cask.Cask, thickness, ends float64) float64 {
	const n = 400
	half := c.Length / 2
	h := c.Length / n
	sum := 0.0
	prevZ, prevR := -half, c.Radius(-half)+thickness
	for i := 1; i <= n; i++ {
		z := -half + float64(i)*h
		r := c.Radius(z) + thickness
		sum += math.Hypot(z-prevZ, r-prevR)
		prevZ, prevR = z, r
	}
	// the chime ends carry on along the line of the stave at the head
	return sum + 2*ends
}

// Rise is how far the middle of a stave stands off the line between its ends once bent:
// the difference of the bilge and head radii, metres.
func Rise(c cask.Cask) float64 { return (c.Bilge - c.Head) / 2 }

// Curvature is the radius a stave's inside face is bent to at the bilge, metres. The cone
// and paraboloid varieties kink there rather than curve, so they take the radius of the
// arc with the same rise, which is how a real stave of theirs is bent.
func Curvature(c cask.Cask) float64 {
	b := c.Bow()
	if math.IsInf(b, 1) && c.Bilge > c.Head {
		arc := c
		arc.Shape = cask.Arc
		return arc.Bow()
	}
	return b
}

// Strain is the stretch of the outer fibres of a stave of a thickness bent to the cask's
// bilge curvature, as a share: half the thickness over the radius of its middle.
func Strain(c cask.Cask, thickness float64) float64 {
	rho := Curvature(c)
	if math.IsInf(rho, 1) {
		return 0
	}
	return thickness / (2*rho + thickness)
}

// Grade is how hard a stave is to bend.
type Grade int

const (
	Easy Grade = iota
	Firm
	Hard
)

func (g Grade) String() string {
	return [...]string{"easy", "firm", "hard"}[g]
}

// Advice is what a grade asks of the cooper.
func (g Grade) Advice() string {
	switch g {
	case Easy:
		return "bends over the cresset fire with the staves wetted"
	case Firm:
		return "needs a long heat and steady watering, or a windlass"
	}
	return "steam the staves first, or use thinner ones"
}

// Rate grades a bending strain. The limits are a cooper's judgement of heated wet oak,
// not measured failure points: white oak takes more than this, but not every stave.
func Rate(strain float64) Grade {
	switch {
	case strain < 0.008:
		return Easy
	case strain < 0.012:
		return Firm
	}
	return Hard
}

// ThickestFor is the thickest stave that bends to a grade for a cask, metres.
func ThickestFor(c cask.Cask, g Grade) (float64, error) {
	limit := map[Grade]float64{Easy: 0.008, Firm: 0.012}[g]
	if limit == 0 {
		return 0, fmt.Errorf("any stave can be bent hard")
	}
	rho := Curvature(c)
	if math.IsInf(rho, 1) {
		return math.Inf(1), nil
	}
	// limit = t / (2 rho + t)  =>  t = 2 rho limit / (1 - limit)
	return 2 * rho * limit / (1 - limit), nil
}

// Oak is the volume of oak in a cask's staves, m3: the shell between the inside and the
// outside of the side, and the chime ends at the head's ring.
func Oak(c cask.Cask, thickness, ends float64) float64 {
	const n = 400
	half := c.Length / 2
	h := c.Length / n
	sum := 0.0
	for i := 0; i <= n; i++ {
		z := -half + float64(i)*h
		r := c.Radius(z)
		w := 2.0
		if i == 0 || i == n {
			w = 1
		} else if i%2 == 1 {
			w = 4
		}
		sum += w * math.Pi * ((r+thickness)*(r+thickness) - r*r)
	}
	shell := sum * h / 3
	r := c.Head / 2
	return shell + 2*ends*math.Pi*((r+thickness)*(r+thickness)-r*r)
}
