// Package stave plans the staves that make up a cask.
//
// Staves are rived or sawn from oak in whatever widths the log gives, so a cooper rarely
// raises a cask from staves all alike. Each stave is jointed so its edges point at the
// cask's axis, narrowing from the bilge to the heads in the same proportion as the cask
// does, and the staves are set up in a ring until one more would close it; the last is
// cut to fit. The figures here are on the stave's outside face.
package stave

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/crozeworks/cask"
)

// Stave is one stave's widths and length.
type Stave struct {
	Bilge float64 // outside width at the middle, metres
	Head  float64 // outside width at the croze
	Cut   bool    // the closing stave, cut down to fit
}

// Plan is a ring of staves for a cask.
type Plan struct {
	Cask      cask.Cask
	Thickness float64 // metres
	Staves    []Stave
	Spare     []float64 // stave widths left over at the bilge
}

// Rings are the outside circumferences at the bilge and at the croze, metres.
func Rings(c cask.Cask, thickness float64) (bilge, head float64) {
	return math.Pi * (c.Bilge + 2*thickness), math.Pi * (c.Head + 2*thickness)
}

// Taper is how much narrower every stave is at the croze than at the bilge, as a share.
func Taper(c cask.Cask, thickness float64) float64 {
	b, h := Rings(c, thickness)
	return h / b
}

// Bevel is the angle each edge of a stave is planed to for n staves, degrees between the
// edge and the outside face: a right angle less half the angle each stave subtends.
func Bevel(n int) float64 {
	if n < 3 {
		return 0
	}
	return 90 - 180/float64(n)
}

func checkCask(c cask.Cask, thickness float64) error {
	if err := c.Validate(); err != nil {
		return err
	}
	if !(thickness > 0) || thickness > c.Head/4 {
		return fmt.Errorf("a stave %.0f mm thick does not suit a head of %.0f mm", thickness*1000, c.Head*1000)
	}
	return nil
}

// Even plans n staves alike, each subtending the same angle. Their face widths are the
// chords of the outside rings.
func Even(c cask.Cask, n int, thickness float64) (Plan, error) {
	if err := checkCask(c, thickness); err != nil {
		return Plan{}, err
	}
	if n < 8 || n > 80 {
		return Plan{}, fmt.Errorf("%d staves is not a cask: use 8 to 80", n)
	}
	rb := c.Bilge/2 + thickness
	rh := c.Head/2 + thickness
	s := Stave{Bilge: 2 * rb * math.Sin(math.Pi/float64(n)), Head: 2 * rh * math.Sin(math.Pi/float64(n))}
	p := Plan{Cask: c, Thickness: thickness}
	for i := 0; i < n; i++ {
		p.Staves = append(p.Staves, s)
	}
	return p, nil
}

// Fit sets up staves of the given bilge widths, in order, until the ring closes, and cuts
// the last to fit. A closing stave narrower than a minimum is not worth jointing, so the
// one before is cut instead and the narrow one kept spare.
func Fit(c cask.Cask, widths []float64, thickness, narrowest float64) (Plan, error) {
	if err := checkCask(c, thickness); err != nil {
		return Plan{}, err
	}
	ring, _ := Rings(c, thickness)
	taper := Taper(c, thickness)
	p := Plan{Cask: c, Thickness: thickness}
	used := 0.0
	for i, w := range widths {
		if !(w > 0) {
			return Plan{}, fmt.Errorf("stave %d has no width", i+1)
		}
		if used+w < ring-1e-9 {
			p.Staves = append(p.Staves, Stave{Bilge: w, Head: w * taper})
			used += w
			continue
		}
		left := ring - used
		if left < narrowest && len(p.Staves) > 0 {
			// widen the closing gap by taking back the last stave and cutting that one
			last := p.Staves[len(p.Staves)-1]
			p.Staves = p.Staves[:len(p.Staves)-1]
			left += last.Bilge
			p.Spare = append(p.Spare, w)
			w = last.Bilge
		}
		p.Staves = append(p.Staves, Stave{Bilge: left, Head: left * taper, Cut: true})
		if left < w-1e-9 {
			p.Spare = append(p.Spare, w-left)
		}
		p.Spare = append(p.Spare, widths[i+1:]...)
		return p, nil
	}
	return Plan{}, fmt.Errorf("the staves cover %.0f mm of the %.0f mm ring: %.0f mm short",
		used*1000, ring*1000, (ring-used)*1000)
}

// Count is how many staves are in the plan.
func (p Plan) Count() int { return len(p.Staves) }

// Covered is the outside ring the plan's staves make at the bilge, metres.
func (p Plan) Covered() float64 {
	sum := 0.0
	for _, s := range p.Staves {
		sum += s.Bilge
	}
	return sum
}

// Narrowest and Widest are the extreme bilge widths in the plan.
func (p Plan) Narrowest() float64 {
	n := math.Inf(1)
	for _, s := range p.Staves {
		n = math.Min(n, s.Bilge)
	}
	return n
}

// Widest is the widest stave at the bilge.
func (p Plan) Widest() float64 {
	w := 0.0
	for _, s := range p.Staves {
		w = math.Max(w, s.Bilge)
	}
	return w
}
