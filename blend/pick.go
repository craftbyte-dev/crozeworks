package blend

import (
	"errors"
	"math"
	"sort"
)

// Want is what a vatting must be.
type Want struct {
	Litres    float64 // at least this much
	Age       float64 // every cask at least this old, days
	Low, High float64 // the strength band the vat should fall in; both zero for any
	Most      int     // casks at most; zero for no limit
}

// Choice is the casks picked for a vatting.
type Choice struct {
	Parts  []Part
	Result Result
	Short  bool // the casks that qualify cannot make the volume
	InBand bool
}

// Pick chooses casks for a vatting. Old stock is precious, so it takes the youngest casks
// that are old enough until the volume is made; then, if the vat's strength falls outside
// the band, it swaps a chosen cask for one left out whenever that brings the strength
// nearer the band without losing the volume.
func Pick(stock []Part, w Want) (Choice, error) {
	if !(w.Litres > 0) {
		return Choice{}, errors.New("a vatting needs a volume")
	}
	if w.High < w.Low {
		return Choice{}, errors.New("the strength band runs the wrong way")
	}
	var fit []Part
	for _, p := range stock {
		if p.Age >= w.Age && p.Litres > 0 {
			fit = append(fit, p)
		}
	}
	if len(fit) == 0 {
		return Choice{Short: true}, nil
	}
	sort.SliceStable(fit, func(i, j int) bool { return fit[i].Age < fit[j].Age })
	var chosen, rest []Part
	total := 0.0
	for _, p := range fit {
		if total < w.Litres && (w.Most == 0 || len(chosen) < w.Most) {
			chosen = append(chosen, p)
			total += p.Litres
		} else {
			rest = append(rest, p)
		}
	}
	banded := w.Low > 0 || w.High > 0
	off := func(parts []Part) float64 {
		r, err := Vat(parts)
		if err != nil || !banded {
			return 0
		}
		switch {
		case r.Strength < w.Low:
			return w.Low - r.Strength
		case r.Strength > w.High:
			return r.Strength - w.High
		}
		return 0
	}
	for round := 0; banded && round < 50 && off(chosen) > 0; round++ {
		best, bi, bj := off(chosen), -1, -1
		for i := range chosen {
			for j := range rest {
				trial := append([]Part(nil), chosen...)
				trial[i] = rest[j]
				vol := 0.0
				for _, p := range trial {
					vol += p.Litres
				}
				if vol < math.Min(w.Litres, total) {
					continue
				}
				if d := off(trial); d < best-1e-12 {
					best, bi, bj = d, i, j
				}
			}
		}
		if bi < 0 {
			break
		}
		chosen[bi], rest[bj] = rest[bj], chosen[bi]
	}
	r, err := Vat(chosen)
	if err != nil {
		return Choice{}, err
	}
	sum := 0.0
	for _, p := range chosen {
		sum += p.Litres
	}
	return Choice{Parts: chosen, Result: r, Short: sum < w.Litres, InBand: off(chosen) == 0}, nil
}
