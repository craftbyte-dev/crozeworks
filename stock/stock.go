// Package stock estimates what each cask in a warehouse holds on a date: its last gauge
// carried forward by the angels' share for where it lies, or its fill if it was never
// gauged.
package stock

import (
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/craftbyte-dev/crozeworks/mature"
	"github.com/craftbyte-dev/crozeworks/strength"
	"github.com/craftbyte-dev/crozeworks/warehouse"
)

// Estimate is a cask's contents worked out for a date.
type Estimate struct {
	Cask     warehouse.Cask
	On       time.Time
	Volume   float64 // litres at 20 C
	Strength float64
	Base     string    // "fill" or the date of the gauge the estimate starts from
	Since    float64   // days from that start to the date
	BaseDate time.Time // the start's date
}

// Alcohol is the estimate's litres of pure alcohol.
func (e Estimate) Alcohol() float64 { return e.Volume * e.Strength }

// Age is the cask's age on the date, days.
func (e Estimate) Age() float64 { return e.Cask.Age(e.On) }

// Of estimates a cask's contents on a date. A cask filled after the date has none.
func Of(f warehouse.File, c warehouse.Cask, on time.Time) (Estimate, error) {
	e := Estimate{Cask: c, On: on}
	if c.Filled.After(on) {
		return e, fmt.Errorf("cask %s is not filled until %s", c.ID, c.Filled.Format(warehouse.DateLayout))
	}
	start, vol, abv, base := c.Filled, c.Volume, c.Strength, "fill"
	soak := true
	if g, ok := c.Latest(on); ok {
		start, vol, base, soak = g.Date, g.Volume, g.Date.Format(warehouse.DateLayout), false
		if g.Strength > 0 {
			abv = g.Strength
		} else {
			// no strength taken: carry the fill strength forward to the gauge
			s, err := carry(f, c, c.Filled, c.Volume, c.Strength, g.Date, true)
			if err != nil {
				return e, err
			}
			abv = s.Strength()
		}
	}
	s, err := carry(f, c, start, vol, abv, on, soak)
	if err != nil {
		return e, err
	}
	e.Volume, e.Strength, e.Base = s.Volume(), s.Strength(), base
	e.BaseDate, e.Since = start, on.Sub(start).Hours()/24
	// samples drawn since leave with the spirit; a gauge already counts those before it
	e.Volume = math.Max(0, e.Volume-c.Drawn(start, on))
	return e, nil
}

// carry follows a cask's spirit from one date to another where it lies.
func carry(f warehouse.File, c warehouse.Cask, from time.Time, litres, abv float64, to time.Time, soak bool) (mature.State, error) {
	m := mature.From(c.Type.Cask, c.Type.Stave, c.Fill)
	if !soak {
		m.Soak = 0
	}
	place := f.Place(c)
	place.Start += from.Sub(c.Filled).Hours() / 24
	days := int(math.Round(to.Sub(from).Hours() / 24))
	states, err := mature.Evaporate(m, strength.FromStrength(litres, abv), place.Air(), mature.DefaultRates,
		days, math.Max(1, float64(days)))
	if err != nil {
		return mature.State{}, fmt.Errorf("cask %s: %w", c.ID, err)
	}
	return states[len(states)-1], nil
}

// All estimates every cask filled by the date, in the file's order.
func All(f warehouse.File, on time.Time) ([]Estimate, error) {
	var out []Estimate
	for _, c := range f.Casks {
		if c.Filled.After(on) {
			continue
		}
		e, err := Of(f, c, on)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, nil
}

// Totals are the sums over estimates.
type Totals struct {
	Casks   int
	Volume  float64
	Alcohol float64
}

// Sum adds estimates up.
func Sum(es []Estimate) Totals {
	var t Totals
	for _, e := range es {
		t.Casks++
		t.Volume += e.Volume
		t.Alcohol += e.Alcohol()
	}
	return t
}

// Due lists the casks filled by a date that have gone unsampled for longer than an
// interval of days, longest unsampled first.
func Due(f warehouse.File, on time.Time, every float64) []warehouse.Cask {
	var out []warehouse.Cask
	for _, c := range f.Casks {
		if c.Filled.After(on) {
			continue
		}
		if on.Sub(c.LastSampled(on)).Hours()/24 >= every {
			out = append(out, c)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].LastSampled(on).Before(out[j].LastSampled(on)) })
	return out
}
