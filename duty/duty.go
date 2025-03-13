// Package duty works out the excise duty on spirit.
//
// Spirit lies in a bonded warehouse with its duty suspended, and duty falls due when it
// leaves bond. Most countries charge on the alcohol in it, not the liquid: Britain and the
// European Union on litres of pure alcohol, the United States on proof gallons, a US
// gallon at 100 proof. Some charge less on the first quantity a producer releases in a
// year, so a scheme is a list of tiers.
package duty

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/craftbyte-dev/crozeworks/strength"
	"github.com/craftbyte-dev/crozeworks/units"
)

// Basis is what a scheme charges on.
type Basis int

const (
	// LPA charges on litres of pure alcohol.
	LPA Basis = iota
	// ProofGallon charges on US proof gallons.
	ProofGallon
)

func (b Basis) String() string {
	if b == ProofGallon {
		return "proof gallon"
	}
	return "litre of pure alcohol"
}

// Plural names a quantity of the basis.
func (b Basis) Plural() string {
	if b == ProofGallon {
		return "proof gallons"
	}
	return "litres of pure alcohol"
}

// BasisNamed reads a basis: lpa or pg.
func BasisNamed(name string) (Basis, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "lpa", "litre", "litres", "pure alcohol":
		return LPA, nil
	case "pg", "proof gallon", "proof gallons":
		return ProofGallon, nil
	}
	return 0, fmt.Errorf("duty is charged per lpa or per pg, not %q", name)
}

// Amount is the quantity of a volume of spirit at a strength the basis charges on.
func (b Basis) Amount(litres, abv float64) float64 {
	if b == ProofGallon {
		return strength.ProofGallons(litres/units.USGallon, abv)
	}
	return strength.Alcohol(litres, abv)
}

// Tier is a rate charged up to a quantity released in a year.
type Tier struct {
	Upto float64 // the year's quantity this rate runs to; 0 for no limit
	Rate float64 // money a unit of the basis
}

// Scheme is a way of charging duty.
type Scheme struct {
	Name     string
	Basis    Basis
	Currency string
	Tiers    []Tier
}

// presets are schemes whose tiers are set in law and change rarely. Flat rates such as
// Britain's change with each budget and are better given as a rate on the command line.
var presets = []Scheme{
	{Name: "us-federal", Basis: ProofGallon, Currency: "USD",
		Tiers: []Tier{{Upto: 100000, Rate: 2.70}, {Upto: 22230000, Rate: 13.34}, {Rate: 13.50}}},
	{Name: "us-federal-flat", Basis: ProofGallon, Currency: "USD", Tiers: []Tier{{Rate: 13.50}}},
}

// Named finds a preset scheme.
func Named(name string) (Scheme, error) {
	n := strings.ToLower(strings.TrimSpace(name))
	for _, s := range presets {
		if s.Name == n {
			return s, nil
		}
	}
	var names []string
	for _, s := range presets {
		names = append(names, s.Name)
	}
	sort.Strings(names)
	return Scheme{}, fmt.Errorf("no duty scheme %q (%s), or give a rate", name, strings.Join(names, ", "))
}

// Flat is a scheme of one rate.
func Flat(rate float64, basis Basis, currency string) (Scheme, error) {
	if !(rate > 0) || math.IsInf(rate, 0) {
		return Scheme{}, fmt.Errorf("a duty rate must be more than zero")
	}
	return Scheme{Name: "flat", Basis: basis, Currency: currency, Tiers: []Tier{{Rate: rate}}}, nil
}

// Validate refuses tiers that do not rise.
func (s Scheme) Validate() error {
	if len(s.Tiers) == 0 {
		return errors.New("a scheme needs a rate")
	}
	prev := 0.0
	for i, t := range s.Tiers {
		last := i == len(s.Tiers)-1
		switch {
		case !(t.Rate >= 0):
			return fmt.Errorf("tier %d has no rate", i+1)
		case !last && t.Upto <= prev:
			return fmt.Errorf("tier %d must run past %g", i+1, prev)
		case last && t.Upto != 0:
			return errors.New("the last tier must run without limit")
		}
		prev = t.Upto
	}
	return nil
}

// Part is the duty charged in one tier.
type Part struct {
	Tier   int
	Amount float64 // of the basis charged at this tier
	Duty   float64
}

// Due is the duty on a quantity of the basis released when some has already been
// released this year, tier by tier.
func (s Scheme) Due(amount, already float64) (total float64, parts []Part, err error) {
	if err := s.Validate(); err != nil {
		return 0, nil, err
	}
	if amount < 0 || already < 0 {
		return 0, nil, errors.New("quantities released cannot be negative")
	}
	start, end := already, already+amount
	lower := 0.0
	for i, t := range s.Tiers {
		upper := t.Upto
		if upper == 0 {
			upper = math.Inf(1)
		}
		lo, hi := math.Max(start, lower), math.Min(end, upper)
		if hi > lo {
			d := (hi - lo) * t.Rate
			parts = append(parts, Part{Tier: i + 1, Amount: hi - lo, Duty: d})
			total += d
		}
		lower = upper
	}
	return total, parts, nil
}

// Spirit is the duty on a volume of spirit at a strength.
func (s Scheme) Spirit(litres, abv, already float64) (float64, error) {
	total, _, err := s.Due(s.Basis.Amount(litres, abv), already)
	return total, err
}
