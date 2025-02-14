package hoop

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/crozeworks/cask"
)

// Seat is where a hoop of an inside diameter comes to rest on a cask, measured from the
// middle: the place on the staves with that outside diameter, between the bilge and the
// stave end. A hoop wider than the bilge falls past it, and one narrower than the stave
// ends will not start.
func Seat(c cask.Cask, staveT, ends, inner float64) (float64, error) {
	half := c.Length/2 + ends
	bilge := 2 * Outside(c, staveT, 0)
	end := 2 * Outside(c, staveT, half)
	switch {
	case inner >= bilge:
		return 0, fmt.Errorf("a hoop %.1f mm across slips over the %.1f mm bilge", inner*1000, bilge*1000)
	case inner < end:
		return 0, fmt.Errorf("a hoop %.1f mm across will not start on %.1f mm stave ends", inner*1000, end*1000)
	}
	lo, hi := 0.0, half
	for i := 0; i < 60; i++ {
		mid := (lo + hi) / 2
		if 2*Outside(c, staveT, mid) > inner {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (lo + hi) / 2, nil
}

// Drive is how far a hoop sitting at a place must be driven towards the bilge to grip
// tighter by a diameter, metres. Near the bilge the staves barely slope, so a little
// tightening there takes a long drive, and too much cannot be had at all.
func Drive(c cask.Cask, staveT, at, tighten float64) (float64, error) {
	if tighten < 0 {
		return 0, fmt.Errorf("tightening cannot be negative")
	}
	want := 2*Outside(c, staveT, at) + tighten
	bilge := 2 * Outside(c, staveT, 0)
	if want > bilge+1e-12 {
		return 0, fmt.Errorf("the staves rise only %.1f mm from there to the bilge, not %.1f mm",
			(bilge-2*Outside(c, staveT, at))*1000, tighten*1000)
	}
	lo, hi := 0.0, math.Abs(at)
	for i := 0; i < 60; i++ {
		mid := (lo + hi) / 2
		if 2*Outside(c, staveT, mid) > want {
			lo = mid
		} else {
			hi = mid
		}
	}
	return math.Abs(at) - (lo+hi)/2, nil
}

// MakeFor is the inside diameter to make a hoop to so it starts a drive's length nearer
// the head than its place and grips when driven home, metres.
func MakeFor(c cask.Cask, staveT, ends, at, drive float64) (float64, error) {
	start := at + drive
	if start > c.Length/2+ends {
		return 0, fmt.Errorf("a %.0f mm drive starts the hoop past the stave ends", drive*1000)
	}
	return 2 * Outside(c, staveT, start), nil
}

// Shrink is how far a hoop must be driven again when a cask dries out and its staves
// shrink across their width by a share, as an empty cask does in a dry store. The ring of
// staves at the hoop gets smaller in proportion.
func Shrink(c cask.Cask, staveT, at, share float64) (float64, error) {
	if share < 0 || share > 0.15 {
		return 0, fmt.Errorf("a shrinkage of %.1f%% is not oak drying in a cask", share*100)
	}
	d := 2 * Outside(c, staveT, at)
	return Drive(c, staveT, at, d*share)
}

// Order is the order a cooper drives the hoops when trussing a cask: the head and quarter
// hoops at the end raised first, then the bilge hoops once the staves are bent, then the
// other end's.
func Order(hoops []Hoop) []string {
	var out []string
	for _, h := range hoops {
		if h.Name != "bilge" {
			out = append(out, h.Name+" hoop at the first end")
		}
	}
	for _, h := range hoops {
		if h.Name == "bilge" {
			out = append(out, "bilge hoops, once the staves are bent")
		}
	}
	for i := len(hoops) - 1; i >= 0; i-- {
		if hoops[i].Name != "bilge" {
			out = append(out, hoops[i].Name+" hoop at the second end")
		}
	}
	return out
}
