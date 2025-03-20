// Package regauge works out a cask's contents by weighing it, and finds casks losing more
// than the angels' share.
//
// Dipping is quick but rough: a bent rod, a dented stave or a cask not quite level throws
// it off by litres. Excise gauging weighs instead. The cask is weighed full, its empty
// weight (its tare, chalked on the head when it was filled) is taken off, and the spirit's
// strength gives its density, which turns the net weight into litres at 20 C.
package regauge

import (
	"errors"
	"fmt"

	"github.com/craftbyte-dev/crozeworks/strength"
)

// Weighing is a cask weighed full.
type Weighing struct {
	Gross    float64 // kg, the cask and its spirit
	Tare     float64 // kg, the cask empty
	Strength float64 // true strength at 20 C
}

// Result is what a weighing finds.
type Result struct {
	Net     float64 // kg of spirit
	Litres  float64 // at 20 C
	Alcohol float64 // litres of pure alcohol
	Density float64 // kg/m3 of the spirit at 20 C
}

// Weigh works out a cask's contents from its weighing.
func Weigh(w Weighing) (Result, error) {
	switch {
	case !(w.Gross > 0) || !(w.Tare > 0):
		return Result{}, errors.New("a weighing needs the gross weight and the tare")
	case w.Tare >= w.Gross:
		return Result{}, fmt.Errorf("a gross of %.1f kg is no more than the %.1f kg tare: the cask is empty", w.Gross, w.Tare)
	case !(w.Strength > 0) || w.Strength > 1:
		return Result{}, errors.New("a weighing needs the spirit's strength")
	}
	rho := strength.Density(w.Strength, strength.Reference)
	net := w.Gross - w.Tare
	litres := net / rho * 1000
	return Result{Net: net, Litres: litres, Alcohol: litres * w.Strength, Density: rho}, nil
}

// Gross is what a cask holding a volume of spirit at a strength should weigh, kg: the
// figure to check a weighbridge against.
func Gross(tare, litres, abv float64) float64 {
	return tare + litres/1000*strength.Density(abv, strength.Reference)
}

// Soaked is how much heavier a cask's tare has become from spirit soaked into its wood,
// kg, for the litres soaked at a strength. A tare chalked on a dry new cask is short by
// this much once the wood has drunk its fill, and a weighing taken against it reads high.
func Soaked(litres, abv float64) float64 {
	return litres / 1000 * strength.Density(abv, strength.Reference)
}

// Check compares a weighing with a dip of the same cask, litres: the dip less the weighing.
// On a new cask the dip usually comes out a few litres lower: the weighing, taken against
// the dry tare, counts the spirit soaked into the oak as contents.
func Check(w Weighing, dipped float64) (float64, error) {
	r, err := Weigh(w)
	if err != nil {
		return 0, err
	}
	return dipped - r.Litres, nil
}
