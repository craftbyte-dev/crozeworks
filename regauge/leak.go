package regauge

import (
	"fmt"
	"math"
	"time"

	"github.com/craftbyte-dev/crozeworks/mature"
	"github.com/craftbyte-dev/crozeworks/strength"
	"github.com/craftbyte-dev/crozeworks/warehouse"
)

// Span is a cask's loss between two gaugings, or between its fill and its first gauge,
// set against what the angels' share should have taken where it lies.
type Span struct {
	From, To time.Time
	Start    float64 // litres at the start
	Actual   float64 // litres at the end, as gauged
	Expected float64 // litres the model says should be left
}

// Days is the span's length.
func (s Span) Days() float64 { return s.To.Sub(s.From).Hours() / 24 }

// Excess is the litres lost beyond the angels' share, a year. A negative excess is a
// cask holding more than it should, which is usually a gauging slip.
func (s Span) Excess() float64 {
	years := s.Days() / 365.25
	if years <= 0 {
		return 0
	}
	return (s.Expected - s.Actual) / years
}

// Ratio is how many times the expected loss the cask actually lost.
func (s Span) Ratio() float64 {
	want := s.Start - s.Expected
	if want <= 0 {
		return math.Inf(1)
	}
	return (s.Start - s.Actual) / want
}

// Verdict is what a cask's spans say.
type Verdict int

const (
	Sound Verdict = iota
	Leaking
	Suspect // holding more than it should: check the gauging
)

func (v Verdict) String() string { return [...]string{"sound", "leaking", "suspect"}[v] }

// Limits are how far a cask may stray from the model before it is called out.
type Limits struct {
	Litres float64 // a year beyond the expected loss
	Ratio  float64 // times the expected loss
}

// DefaultLimits call a cask leaking when it loses two litres a year more than expected
// and half again the expected loss.
var DefaultLimits = Limits{Litres: 2, Ratio: 1.5}

// Judge rates a span.
func (l Limits) Judge(s Span) Verdict {
	switch {
	case s.Excess() > l.Litres && s.Ratio() > l.Ratio:
		return Leaking
	case s.Excess() < -l.Litres:
		return Suspect
	}
	return Sound
}

// Spans works out a cask's spans from its gauges up to a date. Where a gauge gives no
// strength the model's strength carries on.
func Spans(f warehouse.File, c warehouse.Cask, on time.Time, staveT float64) ([]Span, error) {
	place := f.Place(c)
	m := mature.From(c.Type.Cask, staveT, c.Fill)
	from, vol, abv := c.Filled, c.Volume, c.Strength
	var out []Span
	for i, g := range c.Gauges {
		if g.Date.After(on) {
			break
		}
		days := int(g.Date.Sub(from).Hours()/24 + 0.5)
		// the soak is taken only in the cask's first span, while its oak is dry
		mc := m
		if i > 0 {
			mc.Soak = 0
		}
		start := place
		start.Start += from.Sub(c.Filled).Hours() / 24
		states, err := mature.Evaporate(mc, strength.FromStrength(vol, abv), start.Air(), mature.DefaultRates,
			days, math.Max(1, float64(days)))
		if err != nil {
			return nil, fmt.Errorf("cask %s: %w", c.ID, err)
		}
		end := states[len(states)-1]
		out = append(out, Span{From: from, To: g.Date, Start: vol, Actual: g.Volume, Expected: end.Volume()})
		from, vol = g.Date, g.Volume
		abv = end.Strength()
		if g.Strength > 0 {
			abv = g.Strength
		}
	}
	return out, nil
}

// JudgeCask rates a cask by its worst span: a leak over a suspect gauging over sound.
func (l Limits) JudgeCask(spans []Span) (Verdict, Span) {
	worst, at := Sound, Span{}
	for _, s := range spans {
		v := l.Judge(s)
		if v == Leaking || (v == Suspect && worst == Sound) {
			worst, at = v, s
		}
		if worst == Leaking {
			break
		}
	}
	return worst, at
}
