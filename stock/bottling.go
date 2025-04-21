package stock

import (
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/craftbyte-dev/crozeworks/blend"
	"github.com/craftbyte-dev/crozeworks/units"
	"github.com/craftbyte-dev/crozeworks/warehouse"
)

// Bottling is what to aim at when casks are bottled.
type Bottling struct {
	Age      float64 // days a cask must be before it is bottled
	Strength float64 // the bottling strength
	Bottle   float64 // litres a bottle
}

// Ready is a cask's turn to be bottled.
type Ready struct {
	Estimate         // what it holds on the day it comes of age
	Bottles  int     // bottles at the bottling strength
	Water    float64 // litres of water to bring it down
}

// Plan lists every cask with the day it comes of age, from a date on: those already of age
// on the date are ready on it. A cask whose spirit would be weaker than the bottling
// strength by then is bottled as it is.
func Plan(f warehouse.File, from time.Time, b Bottling) ([]Ready, error) {
	switch {
	case b.Age < 0:
		return nil, fmt.Errorf("an age cannot be negative")
	case !(b.Strength > 0) || b.Strength > 1:
		return nil, fmt.Errorf("a bottling strength must be above none and at most all alcohol")
	case !(b.Bottle > 0):
		return nil, fmt.Errorf("a bottle needs a size")
	}
	var out []Ready
	for _, c := range f.Casks {
		day := c.Filled.Add(time.Duration(math.Ceil(b.Age)) * 24 * time.Hour)
		if day.Before(from) {
			day = from
		}
		e, err := Of(f, c, day)
		if err != nil {
			return nil, err
		}
		r := Ready{Estimate: e}
		litres := e.Volume
		if e.Strength > b.Strength {
			w, result, err := blend.Water(e.Volume, e.Strength, b.Strength)
			if err != nil {
				return nil, err
			}
			r.Water, litres = w, result
		}
		if r.Bottles, _, err = blend.Bottles(litres, b.Bottle); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].On.Before(out[j].On) })
	return out, nil
}

// Year is a year's bottlings.
type Year struct {
	Year    int
	Casks   int
	Bottles int
	Alcohol float64
}

// ByYear sums a plan by the year casks come of age.
func ByYear(plan []Ready) []Year {
	var out []Year
	for _, r := range plan {
		y := r.On.Year()
		if len(out) == 0 || out[len(out)-1].Year != y {
			out = append(out, Year{Year: y})
		}
		last := &out[len(out)-1]
		last.Casks++
		last.Bottles += r.Bottles
		last.Alcohol += r.Alcohol()
	}
	return out
}

// Years is a plan's age written as an age statement.
func (b Bottling) Years() string { return units.Age(b.Age) }
