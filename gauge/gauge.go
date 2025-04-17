// Package gauge works out how much spirit is in a part filled cask from a dip.
//
// A cask in a warehouse lies on its side with its bung up. The gauger pushes a rod down
// through the bung to the bottom stave and reads how deep it came out wet: the wet dip.
// The liquid lies level, so at each slice along the cask it fills a segment of that
// slice's circle, and since the slices narrow towards the heads, the same level fills
// less of each slice the further it is from the bung. The contents are the sum of the
// segments, found here by integrating along the cask.
package gauge

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/crozeworks/cask"
)

// slices is how many slices the integration cuts the cask into. The integrand has a kink
// where the level leaves a slice dry, so it takes more than a smooth profile needs.
const slices = 1200

// Segment is the area of a circle of radius r filled to a depth y, m2.
func Segment(r, y float64) float64 {
	if y <= 0 || r <= 0 {
		return 0
	}
	if y >= 2*r {
		return math.Pi * r * r
	}
	d := r - y
	// for a sliver the two terms nearly cancel, and rounding can leave a hair below zero
	a := r*r*math.Acos(d/r) - d*math.Sqrt(2*r*y-y*y)
	return math.Max(0, math.Min(math.Pi*r*r, a))
}

// Lying is the contents of a cask lying bung up with a wet dip, litres. The dip is
// measured inside, from the bottom stave under the bung.
func Lying(c cask.Cask, wet float64) (float64, error) {
	if err := check(c, wet, c.Bilge); err != nil {
		return 0, err
	}
	if wet == 0 {
		return 0, nil
	}
	R := c.Bilge / 2
	area := func(z float64) float64 {
		r := c.Radius(z)
		return Segment(r, wet-(R-r))
	}
	return integrate(area, -c.Length/2, c.Length/2) * 1000, nil
}

// FromDry turns a dry dip, from the inside of the top stave down to the liquid, into a
// wet dip.
func FromDry(c cask.Cask, dry float64) (float64, error) {
	if dry < 0 || dry > c.Bilge {
		return 0, fmt.Errorf("a dry dip of %.0f mm does not fit a bilge of %.0f mm", dry*1000, c.Bilge*1000)
	}
	return c.Bilge - dry, nil
}

// check refuses a dip that does not fit the cask.
func check(c cask.Cask, dip, most float64) error {
	if err := c.Validate(); err != nil {
		return err
	}
	if math.IsNaN(dip) || dip < 0 {
		return fmt.Errorf("a dip cannot be negative")
	}
	if dip > most+1e-9 {
		return fmt.Errorf("a dip of %.0f mm is more than the cask's %.0f mm", dip*1000, most*1000)
	}
	return nil
}

// integrate is Simpson's rule over slices.
func integrate(f func(float64) float64, a, b float64) float64 {
	h := (b - a) / slices
	sum := f(a) + f(b)
	for i := 1; i < slices; i++ {
		w := 2.0
		if i%2 == 1 {
			w = 4
		}
		sum += w * f(a+float64(i)*h)
	}
	return sum * h / 3
}
