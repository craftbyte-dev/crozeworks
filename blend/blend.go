// Package blend works out vattings: casks emptied together, and spirit reduced with
// water to bottling strength.
//
// Alcohol is conserved when spirits are mixed, but volume is not: ethanol and water shrink
// together, so the vat holds a little less than the casks poured into it, and its strength
// is not the volume weighted mean of theirs. The mixing is done on masses, which are
// conserved. The age a vatting may state is that of its youngest part.
package blend

import (
	"errors"
	"fmt"
	"math"

	"github.com/craftbyte-dev/crozeworks/strength"
)

// Part is spirit poured into a vat.
type Part struct {
	Name     string
	Litres   float64 // at 20 C
	Strength float64 // by volume at 20 C
	Age      float64 // days
}

// Result is a vatting.
type Result struct {
	Litres   float64 // at 20 C
	Strength float64
	Alcohol  float64 // litres of pure alcohol
	Youngest float64 // days: the age the vatting may state
	MeanAge  float64 // days, weighted by alcohol
	Shrink   float64 // litres lost to contraction
	Mix      strength.Mix
}

func (p Part) check() error {
	switch {
	case !(p.Litres > 0):
		return fmt.Errorf("%s has no spirit in it", p.Name)
	case !(p.Strength >= 0) || p.Strength > 1:
		return fmt.Errorf("%s has a strength of %s", p.Name, strength.Percent(p.Strength))
	case p.Age < 0:
		return fmt.Errorf("%s has a negative age", p.Name)
	}
	return nil
}

// Vat pours parts together.
func Vat(parts []Part) (Result, error) {
	if len(parts) == 0 {
		return Result{}, errors.New("a vatting needs at least one part")
	}
	var r Result
	var poured, ageWeight float64
	r.Youngest = math.Inf(1)
	for _, p := range parts {
		if err := p.check(); err != nil {
			return Result{}, err
		}
		m := strength.FromStrength(p.Litres, p.Strength)
		r.Mix = r.Mix.Add(m)
		poured += p.Litres
		ageWeight += m.Alcohol() * p.Age
		r.Youngest = math.Min(r.Youngest, p.Age)
	}
	r.Litres = r.Mix.Volume(strength.Reference)
	r.Strength = r.Mix.Strength()
	r.Alcohol = r.Mix.Alcohol()
	r.Shrink = poured - r.Litres
	if r.Alcohol > 0 {
		r.MeanAge = ageWeight / r.Alcohol
	} else {
		r.MeanAge = r.Youngest
	}
	return r, nil
}

// Share is the share by volume of spirit a, at strength sa, to mix with spirit b, at sb,
// to make spirit at a target strength. Contraction keeps it from the plain proportion, so
// it is found by bisection.
func Share(sa, sb, target float64) (float64, error) {
	lo, hi := math.Min(sa, sb), math.Max(sa, sb)
	if target < lo-1e-12 || target > hi+1e-12 {
		return 0, fmt.Errorf("%s and %s cannot make %s", strength.Percent(sa), strength.Percent(sb),
			strength.Percent(target))
	}
	if sa == sb {
		return 1, nil
	}
	at := func(share float64) float64 {
		return strength.FromStrength(share, sa).Add(strength.FromStrength(1-share, sb)).Strength()
	}
	a, b := 0.0, 1.0
	rising := sa > sb
	for i := 0; i < 60; i++ {
		mid := (a + b) / 2
		if (at(mid) < target) == rising {
			a = mid
		} else {
			b = mid
		}
	}
	return (a + b) / 2, nil
}
