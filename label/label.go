// Package label checks a bottling against what its label says: the strength declared
// against the strength measured, and the bottles' fills against the volume declared.
//
// Spirit labels may state a strength a little off the truth, three tenths of a point
// either way under both the European and the American rules. Fills are judged by the
// average system behind the European e mark: a batch must hold the declared volume on
// average, few bottles may fall short by more than the tolerable negative error for
// their size, and none by twice it.
package label

import (
	"errors"
	"fmt"
	"math"
)

// StrengthTolerance is how far a declared strength may be from the measured one, by
// volume.
const StrengthTolerance = 0.003

// Strength judges a declared strength against a measured one.
func Strength(declared, measured float64) (ok bool, off float64) {
	off = measured - declared
	return math.Abs(off) <= StrengthTolerance+1e-12, off
}

// Declare is the strength to put on a label for spirit of a measured strength, to one
// decimal of a percent as labels write it.
func Declare(measured float64) float64 { return math.Round(measured*1000) / 1000 }

// TNE is the tolerable negative error for a bottle of a nominal volume, litres, from the
// European table for prepackages.
func TNE(nominal float64) (float64, error) {
	ml := nominal * 1000
	switch {
	case ml < 5 || ml > 10000:
		return 0, fmt.Errorf("%.0f ml is outside the table, which runs from 5 ml to 10 litres", ml)
	case ml <= 50:
		return nominal * 0.09, nil
	case ml <= 100:
		return 0.0045, nil
	case ml <= 200:
		return nominal * 0.045, nil
	case ml <= 300:
		return 0.009, nil
	case ml <= 500:
		return nominal * 0.03, nil
	case ml <= 1000:
		return 0.015, nil
	}
	return nominal * 0.015, nil
}

// Batch is how a batch of bottles measured up.
type Batch struct {
	Nominal float64 // litres declared on each
	Mean    float64 // litres held on average
	Short   int     // bottles short by more than the tolerable error
	Bad     int     // bottles short by more than twice it
	Count   int
	TNE     float64
}

// Passes is whether the batch meets the average system: a mean of at least the declared
// volume, no more than one bottle in forty short by more than the tolerable error, and
// none by twice it.
func (b Batch) Passes() bool {
	return b.Mean >= b.Nominal-1e-12 && float64(b.Short) <= 0.025*float64(b.Count) && b.Bad == 0
}

// Fills judges a sample of bottles' measured volumes against their nominal volume.
func Fills(nominal float64, volumes []float64) (Batch, error) {
	if len(volumes) == 0 {
		return Batch{}, errors.New("measure at least one bottle")
	}
	tne, err := TNE(nominal)
	if err != nil {
		return Batch{}, err
	}
	b := Batch{Nominal: nominal, Count: len(volumes), TNE: tne}
	sum := 0.0
	for _, v := range volumes {
		if v < 0 {
			return Batch{}, fmt.Errorf("a bottle cannot hold %.3f l", v)
		}
		sum += v
		if v < nominal-tne-1e-12 {
			b.Short++
		}
		if v < nominal-2*tne-1e-12 {
			b.Bad++
		}
	}
	b.Mean = sum / float64(len(volumes))
	return b, nil
}

// Target is the fill to set a filler to so a batch passes with a margin: the declared
// volume and as many standard deviations of the filler's spread as asked.
func Target(nominal, spread, sigmas float64) float64 {
	return nominal + sigmas*spread
}
