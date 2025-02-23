package mature

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/crozeworks/cask"
	"github.com/craftbyte-dev/crozeworks/climate"
	"github.com/craftbyte-dev/crozeworks/stave"
)

// SoakDays is how quickly a new cask's dry staves take up spirit: most of it in the first
// two months, the time constant here.
const SoakDays = 30.0

// SoakShare is how much spirit dry seasoned oak takes up, as a share of the staves' and
// heads' own volume. A new barrel's oak takes up four or five litres.
const SoakShare = 0.09

// Place is where a cask lies: a climate, a kind of warehouse, a floor in it, and the day
// of the year it was filled.
type Place struct {
	Year  climate.Year
	Store climate.Store
	Floor int
	Start float64 // day of the year the cask was filled, from 0
}

// Air is the air at the place on each day from filling.
func (p Place) Air() Air {
	return func(day float64) climate.Air { return p.Store.Inside(p.Year, p.Floor, p.Start+day) }
}

// Validate refuses a place that is not in its store.
func (p Place) Validate() error {
	if err := p.Year.Validate(); err != nil {
		return err
	}
	if p.Floor < 0 || p.Floor >= 2*p.Store.Floors+2 {
		return fmt.Errorf("floor %d is not in a %s store", p.Floor, p.Store.Name)
	}
	return nil
}

// From makes the model's cask from its measures. A new cask, on its first fill, also
// soaks up spirit into its dry oak; a refill's oak is already wet through.
func From(c cask.Cask, staveT float64, fill int) Cask {
	m := Cask{Volume: c.Volume(), Surface: c.Surface()}
	if fill <= 1 {
		oak := stave.Oak(c, staveT, 0) + 2*math.Pi*c.Head*c.Head/4*staveT
		m.Soak = SoakShare * oak * 1000
	}
	return m
}

// soaked is the litres of spirit dry oak has taken up by a day.
func soaked(capacity, day float64) float64 {
	return capacity * (1 - math.Exp(-day/SoakDays))
}
