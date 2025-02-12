// Package hoop works out the hoops that hold a cask's staves together.
//
// A barrel usually wears six: a head hoop at each chime, a quarter hoop inside each, and
// a bilge hoop either side of the bung. Each is a band of iron riveted into a ring a
// little smaller than the place it is to sit, then driven down the slope of the staves
// until it grips. Because the staves slope, a hoop's two edges sit on different
// diameters, and the iron is flared by hammering one edge thinner so it lies flat.
package hoop

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/crozeworks/cask"
)

// Hoop is a hoop's place and iron.
type Hoop struct {
	Name      string
	At        float64 // distance of the hoop's middle from the cask's middle, metres
	Width     float64 // of the iron
	Thickness float64
}

// Iron is what to cut and how to shape it for one hoop.
type Iron struct {
	Hoop
	Inner  float64 // inside diameter at the hoop's middle when seated, metres
	Narrow float64 // inside diameter at the edge nearer the head
	Wide   float64 // inside diameter at the edge nearer the bilge
	Flare  float64 // how much longer the wide edge is than the narrow one, metres
	Length float64 // the iron to cut, overlap included
}

// Outside is the outside radius of the staves at a distance from the cask's middle,
// metres. Past the heads the staves run on straight at the slope they had at the head,
// to make the chime.
func Outside(c cask.Cask, thickness, z float64) float64 {
	half := c.Length / 2
	a := math.Abs(z)
	if a <= half {
		return c.Radius(a) + thickness
	}
	return c.Radius(half) + thickness - Slope(c, half)*(a-half)
}

// Slope is how fast the staves' radius falls along the cask at a distance from the
// middle, metres a metre.
func Slope(c cask.Cask, z float64) float64 {
	const dz = 1e-5
	half := c.Length / 2
	a := math.Min(math.Abs(z), half)
	lo, hi := math.Max(0, a-dz), math.Min(half, a+dz)
	if hi <= lo {
		return 0
	}
	return (c.Radius(lo) - c.Radius(hi)) / (hi - lo)
}

// Standard places six hoops on a cask in the usual way: head hoops a little in from the
// stave ends, quarter hoops a third of the way in from them towards the middle, and
// bilge hoops a third of the half length either side of the bung.
func Standard(c cask.Cask, ends, width, thickness float64) []Hoop {
	half := c.Length/2 + ends
	head := half - width/2 - 0.012
	quarter := half - (half-c.Length/6)/3
	bilge := c.Length / 6
	return []Hoop{
		{Name: "head", At: head, Width: width, Thickness: thickness},
		{Name: "quarter", At: quarter, Width: width, Thickness: thickness},
		{Name: "bilge", At: bilge, Width: width * 1.25, Thickness: thickness},
	}
}

// Cut works out the iron for a hoop on a cask, with the overlap left for the rivets. A
// hoop sits over both ends of a cask, so each worked out here is cut twice.
func Cut(c cask.Cask, staveT float64, h Hoop, overlap float64) (Iron, error) {
	half := c.Length / 2
	if h.At < 0 || h.At-h.Width/2 > half+0.1 {
		return Iron{}, fmt.Errorf("the %s hoop at %.0f mm is off the cask", h.Name, h.At*1000)
	}
	if !(h.Width > 0) || !(h.Thickness > 0) {
		return Iron{}, fmt.Errorf("the %s hoop needs a width and a thickness of iron", h.Name)
	}
	if overlap < 0 {
		return Iron{}, fmt.Errorf("an overlap cannot be negative")
	}
	in := 2 * Outside(c, staveT, h.At)
	narrow := 2 * Outside(c, staveT, h.At+h.Width/2)
	wide := 2 * Outside(c, staveT, math.Max(0, h.At-h.Width/2))
	mean := math.Pi * (in + h.Thickness)
	return Iron{
		Hoop: h, Inner: in, Narrow: narrow, Wide: wide,
		Flare:  math.Pi * (wide - narrow),
		Length: mean + overlap,
	}, nil
}

// Set cuts every hoop of a set.
func Set(c cask.Cask, staveT float64, hoops []Hoop, overlap float64) ([]Iron, error) {
	out := make([]Iron, 0, len(hoops))
	for _, h := range hoops {
		iron, err := Cut(c, staveT, h, overlap)
		if err != nil {
			return nil, err
		}
		out = append(out, iron)
	}
	return out, nil
}

// Total is the length of iron for a set cut for both ends of a cask, metres.
func Total(set []Iron) float64 {
	sum := 0.0
	for _, i := range set {
		sum += 2 * i.Length
	}
	return sum
}
