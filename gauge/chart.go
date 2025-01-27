package gauge

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/crozeworks/cask"
)

// WetFor is the wet dip at which a cask in a position holds a volume, metres: the depth
// to fill to, or to expect when that much has been put in. Contents rise steadily with
// the dip, so bisection finds it.
func WetFor(c cask.Cask, p Position, litres float64) (float64, error) {
	if err := c.Validate(); err != nil {
		return 0, err
	}
	whole := c.Volume()
	if math.IsNaN(litres) || litres < 0 || litres > whole*1.0005 {
		return 0, fmt.Errorf("%.1f litres does not fit a cask of %.1f litres", litres, whole)
	}
	lo, hi := 0.0, Depth(c, p)
	for i := 0; i < 50; i++ {
		mid := (lo + hi) / 2
		v, err := Contents(c, p, mid)
		if err != nil {
			return 0, err
		}
		if v < litres {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (lo + hi) / 2, nil
}

// FillTo is the wet dip to fill a cask to so it keeps an ullage, a share of its volume
// left as air. New spirit is filled leaving room for it to swell in a warm summer.
func FillTo(c cask.Cask, p Position, ullage float64) (float64, error) {
	if ullage < 0 || ullage >= 1 {
		return 0, fmt.Errorf("an ullage of %.0f%% is not a part of the cask", ullage*100)
	}
	return WetFor(c, p, c.Volume()*(1-ullage))
}

// Line is one line of a dip chart.
type Line struct {
	Wet      float64 // metres
	Contents float64 // litres
}

// ByDepth makes a dip chart with a line for every step of wet dip, from empty to full.
func ByDepth(c cask.Cask, p Position, step float64) ([]Line, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	depth := Depth(c, p)
	if !(step > 0) || depth/step > 2000 {
		return nil, fmt.Errorf("a step of %.1f mm makes no chart for %.0f mm", step*1000, depth*1000)
	}
	var out []Line
	for i := 0; ; i++ {
		wet := math.Min(float64(i)*step, depth)
		v, err := Contents(c, p, wet)
		if err != nil {
			return nil, err
		}
		out = append(out, Line{Wet: wet, Contents: v})
		if wet >= depth {
			return out, nil
		}
	}
}

// ByVolume makes a dip chart with a line for every step of contents: the dip at which
// the cask holds each.
func ByVolume(c cask.Cask, p Position, step float64) ([]Line, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	whole := c.Volume()
	if !(step > 0) || whole/step > 2000 {
		return nil, fmt.Errorf("a step of %.2f litres makes no chart for %.1f litres", step, whole)
	}
	var out []Line
	for v := 0.0; v < whole; v += step {
		wet, err := WetFor(c, p, v)
		if err != nil {
			return nil, err
		}
		out = append(out, Line{Wet: wet, Contents: v})
	}
	return append(out, Line{Wet: Depth(c, p), Contents: whole}), nil
}
