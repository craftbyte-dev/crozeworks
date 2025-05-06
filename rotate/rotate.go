// Package rotate plans the moving of casks between floors so a batch matures alike.
//
// The top of a tall store runs hot and its casks mature fast; the ground floor runs cool
// and slow. Some distillers move casks down and up through their years so a batch ends
// even. A cask's maturing so far is counted as equivalent years at 15 C, the oak's
// warmth summed day by day at its floor, and the batch's furthest and least matured casks
// are paired to swap places.
package rotate

import (
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/craftbyte-dev/crozeworks/mature"
	"github.com/craftbyte-dev/crozeworks/warehouse"
)

// Dose is a cask's maturing up to a date, as equivalent years at 15 C where it lies.
func Dose(f warehouse.File, c warehouse.Cask, on time.Time) float64 {
	days := int(math.Floor(c.Age(on)))
	if days <= 0 {
		return 0
	}
	air := f.AirFrom(c, c.Filled)
	sum := 0.0
	for d := 1; d <= days; d++ {
		sum += mature.Warmth(air(float64(d)).Temp)
	}
	return sum / 365.25
}

// Swap is two casks to change places.
type Swap struct {
	Fast, Slow warehouse.Cask
	FastDose   float64
	SlowDose   float64
	Batch      int // the year the batch was filled
}

// Gap is how far apart the two casks have matured, equivalent years.
func (s Swap) Gap() float64 { return s.FastDose - s.SlowDose }

// Plan pairs the casks of each year's fill: the furthest matured with the least, then the
// next two, so long as they lie on different floors and differ by at least a gap.
func Plan(f warehouse.File, on time.Time, gap float64) ([]Swap, error) {
	if gap < 0 {
		return nil, fmt.Errorf("a gap cannot be negative")
	}
	type dosed struct {
		c    warehouse.Cask
		dose float64
	}
	batches := map[int][]dosed{}
	for _, c := range f.Casks {
		if !c.At.Placed() || c.Filled.After(on) {
			continue
		}
		y := c.Filled.Year()
		batches[y] = append(batches[y], dosed{c, Dose(f, c, on)})
	}
	years := make([]int, 0, len(batches))
	for y := range batches {
		years = append(years, y)
	}
	sort.Ints(years)
	var out []Swap
	for _, y := range years {
		b := batches[y]
		sort.SliceStable(b, func(i, j int) bool { return b[i].dose > b[j].dose })
		lo, hi := 0, len(b)-1
		for lo < hi {
			fast, slow := b[lo], b[hi]
			if fast.dose-slow.dose < gap {
				break
			}
			if fast.c.At.Floor != slow.c.At.Floor {
				out = append(out, Swap{Fast: fast.c, Slow: slow.c, FastDose: fast.dose, SlowDose: slow.dose, Batch: y})
				lo++
				hi--
				continue
			}
			// same floor: there is nothing to gain by swapping these, try the next slowest
			hi--
		}
	}
	return out, nil
}
