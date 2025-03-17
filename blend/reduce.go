package blend

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/crozeworks/strength"
)

// Water is the litres of water at 20 C to add to spirit to bring it down to a strength,
// and the volume that results. The alcohol is unchanged, so the result's volume is fixed
// by the target; the water to reach it is more than the difference in volumes, since the
// water and spirit shrink together.
func Water(litres, from, to float64) (water, result float64, err error) {
	switch {
	case !(litres > 0):
		return 0, 0, fmt.Errorf("there is no spirit to reduce")
	case !(to > 0) || to > from:
		return 0, 0, fmt.Errorf("water cannot take %s to %s", strength.Percent(from), strength.Percent(to))
	}
	m := strength.FromStrength(litres, from)
	result = m.Alcohol() / to
	// more water lowers the strength steadily, so bisect on the water's mass
	lo, hi := 0.0, m.Water+m.Ethanol*20
	for i := 0; i < 80; i++ {
		mid := (lo + hi) / 2
		if (strength.Mix{Ethanol: m.Ethanol, Water: m.Water + mid}).Strength() > to {
			lo = mid
		} else {
			hi = mid
		}
	}
	added := (lo + hi) / 2
	return added / strength.WaterDensity(strength.Reference) * 1000, result, nil
}

// Step is one stage of a reduction.
type Step struct {
	From, To float64
	Water    float64 // litres added at this stage
	Volume   float64 // litres after it
}

// Stages plans a reduction in steps of at most a given number of points of strength,
// resting the spirit between each, as is done to keep cask strength spirit from turning
// cloudy when water hits it.
func Stages(litres, from, to, most float64) ([]Step, error) {
	if !(most > 0) {
		return nil, fmt.Errorf("each stage must take off some strength")
	}
	if _, _, err := Water(litres, from, to); err != nil {
		return nil, err
	}
	n := int(math.Ceil((from-to)/most - 1e-9))
	if n < 1 {
		n = 1
	}
	var out []Step
	vol, at := litres, from
	for i := 1; i <= n; i++ {
		next := from - (from-to)*float64(i)/float64(n)
		w, v, err := Water(vol, at, next)
		if err != nil {
			return nil, err
		}
		out = append(out, Step{From: at, To: next, Water: w, Volume: v})
		vol, at = v, next
	}
	return out, nil
}

// Bottles is how many bottles of a size a volume fills, and the litres left over.
func Bottles(litres, size float64) (int, float64, error) {
	if !(size > 0) {
		return 0, 0, fmt.Errorf("a bottle needs a size")
	}
	if litres < 0 {
		return 0, 0, fmt.Errorf("there is no spirit to bottle")
	}
	n := int(math.Floor(litres/size + 1e-9))
	return n, math.Max(0, litres-float64(n)*size), nil
}
