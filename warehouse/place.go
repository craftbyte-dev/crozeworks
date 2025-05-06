package warehouse

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/craftbyte-dev/crozeworks/climate"
	"github.com/craftbyte-dev/crozeworks/gauge"
	"github.com/craftbyte-dev/crozeworks/mature"
	"github.com/craftbyte-dev/crozeworks/strength"
	"github.com/craftbyte-dev/crozeworks/units"
)

// Position is where a cask lies: a floor, a rick (a row of racks or a run of dunnage),
// the tier up from the floor and the place along the tier. A cask with no rick has not
// been given a place.
type Position struct {
	Floor    int
	Rick     string
	Tier     int
	Position int
}

// Placed is whether the cask has been given a place.
func (p Position) Placed() bool { return p.Rick != "" }

func (p Position) String() string {
	if !p.Placed() {
		return "no place"
	}
	return fmt.Sprintf("floor %d rick %s tier %d place %d", p.Floor, p.Rick, p.Tier, p.Position)
}

type rawAt struct {
	Floor    int    `json:"floor"`
	Rick     string `json:"rick"`
	Tier     int    `json:"tier"`
	Position int    `json:"position"`
}

func (r rawAt) convert() (Position, error) {
	p := Position{Floor: r.Floor, Rick: strings.TrimSpace(r.Rick), Tier: r.Tier, Position: r.Position}
	switch {
	case p.Rick == "":
		return p, errors.New("its place needs a rick")
	case p.Floor < 0:
		return p, errors.New("its floor cannot be below the ground floor, 0")
	case p.Tier < 1 || p.Tier > 12:
		return p, fmt.Errorf("tier %d: tiers count up from 1 to at most 12", p.Tier)
	case p.Position < 1:
		return p, fmt.Errorf("place %d: places along a tier count from 1", p.Position)
	}
	return p, nil
}

// Gauge is a cask's contents measured on a day.
type Gauge struct {
	Date     time.Time
	Volume   float64 // litres
	Strength float64 // by volume at 20 C; 0 when not taken
}

type rawGauge struct {
	Date     string `json:"date"`
	Volume   string `json:"volume"`
	Wet      string `json:"wet"`
	Strength string `json:"strength"`
}

func (r rawGauge) convert(c Cask) (Gauge, error) {
	var g Gauge
	var err error
	if g.Date, err = time.Parse(DateLayout, r.Date); err != nil {
		return g, fmt.Errorf("date %q is not a date written 2014-03-12", r.Date)
	}
	if !g.Date.After(c.Filled) {
		return g, fmt.Errorf("taken on %s, before the cask was filled", r.Date)
	}
	switch {
	case r.Volume != "" && r.Wet != "":
		return g, errors.New("give a volume or a wet dip, not both")
	case r.Volume != "":
		if g.Volume, err = units.Parse(r.Volume, units.Volume); err != nil {
			return g, err
		}
		if g.Volume < 0 || g.Volume > c.Type.Volume()*(1+Tolerance) {
			return g, fmt.Errorf("%.1f litres does not fit a %s", g.Volume, c.Type.Name)
		}
	case r.Wet != "":
		wet, err := units.Parse(r.Wet, units.Length)
		if err != nil {
			return g, err
		}
		if g.Volume, err = gauge.Lying(c.Type.Cask, wet); err != nil {
			return g, err
		}
	default:
		return g, errors.New("needs a volume or a wet dip")
	}
	if r.Strength != "" {
		if g.Strength, err = strength.Parse(r.Strength); err != nil {
			return g, err
		}
	}
	return g, nil
}

// Place is where the cask lies, for the maturation model: the warehouse's climate and
// kind, the cask's floor, and the day of the year it was filled.
func (f File) Place(c Cask) mature.Place {
	return mature.Place{Year: f.Climate, Store: f.Store, Floor: c.At.Floor, Start: float64(c.Filled.YearDay() - 1)}
}

// Latest is the cask's last gauge on or before a date, and whether there is one.
func (c Cask) Latest(on time.Time) (Gauge, bool) {
	for i := len(c.Gauges) - 1; i >= 0; i-- {
		if !c.Gauges[i].Date.After(on) {
			return c.Gauges[i], true
		}
	}
	return Gauge{}, false
}

// Sample is spirit drawn from a cask to nose or show, which leaves the cask for good.
type Sample struct {
	Date   time.Time
	Volume float64 // litres
}

type rawSample struct {
	Date   string `json:"date"`
	Volume string `json:"volume"`
}

func (r rawSample) convert(c Cask) (Sample, error) {
	var s Sample
	var err error
	if s.Date, err = time.Parse(DateLayout, r.Date); err != nil {
		return s, fmt.Errorf("date %q is not a date written 2014-03-12", r.Date)
	}
	if s.Date.Before(c.Filled) {
		return s, fmt.Errorf("taken on %s, before the cask was filled", r.Date)
	}
	if s.Volume, err = units.Positive(r.Volume, units.Volume); err != nil {
		return s, err
	}
	if s.Volume > 5 {
		return s, fmt.Errorf("%.1f litres is a draw, not a sample", s.Volume)
	}
	return s, nil
}

// Drawn is the litres sampled from the cask after one date and up to another.
func (c Cask) Drawn(after, upto time.Time) float64 {
	sum := 0.0
	for _, s := range c.Samples {
		if s.Date.After(after) && !s.Date.After(upto) {
			sum += s.Volume
		}
	}
	return sum
}

// LastSampled is the date the cask was last sampled by a date, or its fill.
func (c Cask) LastSampled(on time.Time) time.Time {
	last := c.Filled
	for _, s := range c.Samples {
		if !s.Date.After(on) && s.Date.After(last) {
			last = s.Date
		}
	}
	return last
}

// Move is a cask moved from one place to another: where it lay before the date.
type Move struct {
	Date time.Time
	From Position
}

type rawMove struct {
	Date string `json:"date"`
	From *rawAt `json:"from"`
}

func (r rawMove) convert(c Cask) (Move, error) {
	var m Move
	var err error
	if m.Date, err = time.Parse(DateLayout, r.Date); err != nil {
		return m, fmt.Errorf("date %q is not a date written 2014-03-12", r.Date)
	}
	if !m.Date.After(c.Filled) {
		return m, fmt.Errorf("moved on %s, before the cask was filled", r.Date)
	}
	if r.From == nil {
		return m, errors.New("needs the place it was moved from")
	}
	if m.From, err = r.From.convert(); err != nil {
		return m, err
	}
	return m, nil
}

// PlaceOn is where the cask lay on a date: where its first move after the date took it
// from, or where it lies now.
func (c Cask) PlaceOn(on time.Time) Position {
	for _, m := range c.Moves {
		if on.Before(m.Date) {
			return m.From
		}
	}
	return c.At
}

// AirFrom is the air around a cask on each day counted from a date, following it from
// floor to floor as it was moved.
func (f File) AirFrom(c Cask, from time.Time) mature.Air {
	start := f.Place(c).Start + from.Sub(c.Filled).Hours()/24
	return func(day float64) climate.Air {
		on := from.Add(time.Duration(day*24) * time.Hour)
		return f.Store.Inside(f.Climate, c.PlaceOn(on).Floor, start+day)
	}
}
