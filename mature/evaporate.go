// Package mature follows spirit in a cask through the years: what the wood lets out, the
// angels' share, and what it gives in.
//
// Water and alcohol leave through the staves as vapour. Alcohol always leaves, at a rate
// set by its vapour pressure in the spirit, its activity times its saturated pressure.
// Water leaves in proportion to how dry the air is: in a damp Scottish warehouse little
// water goes and the alcohol leaving lowers the strength, while at the top of a Kentucky
// rickhouse in summer the water goes faster and the strength rises. Ethanol and water
// mix far from ideally, so their activities come from Van Laar's equation.
package mature

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/crozeworks/climate"
	"github.com/craftbyte-dev/crozeworks/strength"
)

// Molar masses, kg a mole.
const (
	EthanolMolar = 0.04607
	WaterMolar   = 0.018015
)

// Van Laar constants for ethanol (1) and water (2).
const (
	vanLaar12 = 1.6798
	vanLaar21 = 0.9227
)

// Activities are the activities of ethanol and water in a mix.
func Activities(m strength.Mix) (ethanol, water float64) {
	ne, nw := m.Ethanol/EthanolMolar, m.Water/WaterMolar
	if ne+nw == 0 {
		return 0, 0
	}
	x1 := ne / (ne + nw)
	x2 := 1 - x1
	if x1 == 0 {
		return 0, 1
	}
	if x2 == 0 {
		return 1, 0
	}
	d := vanLaar12*x1 + vanLaar21*x2
	g1 := math.Exp(vanLaar12 * math.Pow(vanLaar21*x2/d, 2))
	g2 := math.Exp(vanLaar21 * math.Pow(vanLaar12*x1/d, 2))
	return x1 * g1, x2 * g2
}

// Rates are how readily the staves let water and ethanol through, kg a square metre a day
// for each kPa driving them. The defaults are set so a barrel of new make at 63.5% in a
// damp dunnage store at 9.5 C loses two percent of its volume a year and falls 0.4 of a
// point, the usual Scottish figures.
type Rates struct {
	Water, Ethanol float64
}

// DefaultRates are the calibrated rates.
var DefaultRates = Rates{Water: 0.0105, Ethanol: 0.00254}

// Loss is what leaves a cask's spirit in a day in some air, kg of ethanol and water.
func (r Rates) Loss(m strength.Mix, surface float64, air climate.Air) (ethanol, water float64) {
	ae, aw := Activities(m)
	ethanol = r.Ethanol * surface * climate.EthanolVapour(air.Temp) * ae
	water = r.Water * surface * climate.WaterVapour(air.Temp) * aw * (1 - air.Humidity)
	return math.Min(ethanol, m.Ethanol), math.Min(water, m.Water)
}

// Cask is what the model needs to know of a cask.
type Cask struct {
	Volume  float64 // litres it holds
	Surface float64 // m2 of oak the spirit wets
	Soak    float64 // litres of spirit its dry oak will take up, for a new cask
}

// State is a cask's spirit on a day.
type State struct {
	Day    float64
	Mix    strength.Mix
	Soaked float64 // litres taken up into the wood so far
}

// Volume is the spirit's volume at 20 C, litres.
func (s State) Volume() float64 { return s.Mix.Volume(strength.Reference) }

// Strength is the spirit's strength at 20 C.
func (s State) Strength() float64 { return s.Mix.Strength() }

// Air gives the air around a cask on a day from filling.
type Air func(day float64) climate.Air

// Steady is air that never changes.
func Steady(temp, humidity float64) Air {
	return func(float64) climate.Air { return climate.Air{Temp: temp, Humidity: humidity} }
}

// Evaporate follows a cask filled with a mix for some days, a day at a time, and returns
// its state at the fill, on the first day past each interval of days, and on the last day.
// An interval may be fractional, such as a year of 365.25 days.
func Evaporate(c Cask, fill strength.Mix, air Air, r Rates, days int, interval float64) ([]State, error) {
	if !(c.Surface > 0) || !(c.Volume > 0) {
		return nil, fmt.Errorf("a cask needs a volume and a surface")
	}
	if days < 0 || !(interval >= 1) {
		return nil, fmt.Errorf("follow a cask for whole days, reporting at least every day")
	}
	// casks of a standard size run a few percent either side of its typical volume
	if fill.Volume(strength.Reference) > c.Volume*1.03 {
		return nil, fmt.Errorf("%.1f litres does not fit a %.1f litre cask", fill.Volume(strength.Reference), c.Volume)
	}
	m := fill
	out := []State{{Day: 0, Mix: m}}
	for d := 1; d <= days; d++ {
		e, w := r.Loss(m, c.Surface, air(float64(d)))
		m = strength.Mix{Ethanol: m.Ethanol - e, Water: m.Water - w}
		if c.Soak > 0 {
			// the wood drinks the spirit whole, at its own strength
			drink := soaked(c.Soak, float64(d)) - soaked(c.Soak, float64(d-1))
			if v := m.Volume(strength.Reference); v > 0 {
				m = m.Scale(math.Max(0, 1-drink/v))
			}
		}
		crossed := math.Floor(float64(d)/interval) > math.Floor(float64(d-1)/interval)
		if crossed || d == days {
			out = append(out, State{Day: float64(d), Mix: m, Soaked: soaked(c.Soak, float64(d))})
		}
	}
	return out, nil
}
