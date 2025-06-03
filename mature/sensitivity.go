package mature

import (
	"fmt"

	"github.com/craftbyte-dev/crozeworks/strength"
)

// Cell is a year in steady air: the share of the volume lost and the change in strength.
type Cell struct {
	Temp, Humidity float64
	Loss           float64 // share of the volume
	Change         float64 // in strength by volume, plus when it rises
}

// Grid works out a year in steady air at every temperature and humidity, for a cask
// filled with spirit at a strength. It shows where the strength turns from falling to
// rising: the line between a damp Scottish warehouse and a hot dry one.
func Grid(c Cask, abv float64, temps, humidities []float64) ([][]Cell, error) {
	if len(temps) == 0 || len(humidities) == 0 {
		return nil, fmt.Errorf("a grid needs temperatures and humidities")
	}
	fill := strength.FromStrength(c.Volume*0.99, abv)
	out := make([][]Cell, len(temps))
	for i, t := range temps {
		for _, h := range humidities {
			if h <= 0 || h >= 1 {
				return nil, fmt.Errorf("a humidity of %.0f%% is not air", h*100)
			}
			states, err := Evaporate(c, fill, Steady(t, h), DefaultRates, 365, 365)
			if err != nil {
				return nil, err
			}
			end := states[len(states)-1]
			out[i] = append(out[i], Cell{Temp: t, Humidity: h, Loss: 1 - end.Volume()/states[0].Volume(),
				Change: end.Strength() - abv})
		}
	}
	return out, nil
}

// Balance is the humidity at which a year in steady air at a temperature leaves the
// strength where it was, found by bisection; below it the strength rises.
func Balance(c Cask, abv, temp float64) (float64, error) {
	change := func(h float64) (float64, error) {
		g, err := Grid(c, abv, []float64{temp}, []float64{h})
		if err != nil {
			return 0, err
		}
		return g[0][0].Change, nil
	}
	lo, hi := 0.05, 0.99
	clo, err := change(lo)
	if err != nil {
		return 0, err
	}
	chi, _ := change(hi)
	if clo < 0 || chi > 0 {
		return 0, fmt.Errorf("at %.1f C the strength does not turn between 5 and 99 percent humidity", temp)
	}
	for i := 0; i < 40; i++ {
		mid := (lo + hi) / 2
		cm, _ := change(mid)
		if cm > 0 {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (lo + hi) / 2, nil
}
