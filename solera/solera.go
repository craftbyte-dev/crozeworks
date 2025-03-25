// Package solera follows a solera, the fractional blending system of the sherry bodegas.
//
// The butts stand in rows called scales. The bottom row, the solera itself, holds the
// oldest wine; above it stand the criaderas, the first holding wine a little younger and
// so on up to the youngest. At each saca a share of every butt in the solera is drawn
// off for bottling and made up from the first criadera, which is made up from the second,
// and so up the rows, the youngest being made up with new wine. No butt is ever emptied,
// so the solera holds wine of every age back to its founding, and settles to a mean age
// set by the number of scales, the share drawn and how often.
package solera

import (
	"errors"
	"fmt"
	"math"
)

// System is a solera's rows and how it is worked.
type System struct {
	Scales   int     // rows, the solera and its criaderas together
	Volume   float64 // litres in each row when full
	Share    float64 // drawn from each row at a saca, 0 to 1
	PerYear  int     // sacas a year
	Loss     float64 // share of a row's volume lost to the air in a year
	NewAge   float64 // age of the new wine fed into the top row, years
	StartAge float64 // age of the wine the rows were first filled with, years
}

// Validate refuses a system that cannot be worked.
func (s System) Validate() error {
	switch {
	case s.Scales < 1 || s.Scales > 12:
		return fmt.Errorf("a solera of %d scales: give 1 to 12", s.Scales)
	case !(s.Volume > 0):
		return errors.New("each scale needs a volume")
	case !(s.Share > 0) || s.Share > 0.5:
		return fmt.Errorf("drawing %.0f%% a saca is not a solera: draw more than none and at most half", s.Share*100)
	case s.PerYear < 1 || s.PerYear > 12:
		return fmt.Errorf("%d sacas a year: give 1 to 12", s.PerYear)
	case s.Loss < 0 || s.Loss > 0.2:
		return fmt.Errorf("a loss of %.0f%% a year is not a bodega's", s.Loss*100)
	case s.NewAge < 0 || s.StartAge < 0:
		return errors.New("ages cannot be negative")
	}
	return nil
}

// Interval is the years between sacas.
func (s System) Interval() float64 { return 1 / float64(s.PerYear) }

// Row is one scale's wine: its volume held as litres in bins of age, one bin a saca
// interval wide, so the ages of every wine in it can be told. Ages are kept to the nearest
// interval, which is exact when the new and founding wines' ages differ by whole ones.
type Row struct {
	Bins []float64 // litres by age, bin i holding wine of age i intervals
	base float64   // age of bin 0, years
}

// Volume is the row's litres.
func (r Row) Volume() float64 {
	v := 0.0
	for _, b := range r.Bins {
		v += b
	}
	return v
}

// age is the age in years of a bin.
func (r Row) age(i int, s System) float64 { return r.base + float64(i)*s.Interval() }

// MeanAge is the row's volume weighted mean age, years.
func (r Row) MeanAge(s System) float64 {
	v, sum := 0.0, 0.0
	for i, b := range r.Bins {
		v += b
		sum += b * r.age(i, s)
	}
	if v == 0 {
		return 0
	}
	return sum / v
}

// draw takes a share of the row out, of every age alike.
func (r *Row) draw(share float64) Row {
	out := Row{Bins: make([]float64, len(r.Bins)), base: r.base}
	for i, b := range r.Bins {
		out.Bins[i] = b * share
		r.Bins[i] = b * (1 - share)
	}
	return out
}

// pour adds wine to the row, matching bins by age.
func (r *Row) pour(w Row, s System) {
	for i, b := range w.Bins {
		if b == 0 {
			continue
		}
		j := int(math.Round((w.age(i, s) - r.base) / s.Interval()))
		for j >= len(r.Bins) {
			r.Bins = append(r.Bins, 0)
		}
		if j < 0 {
			// younger than anything held: shift the row's bins along to make room
			pad := make([]float64, -j)
			r.Bins = append(pad, r.Bins...)
			r.base = w.age(i, s)
			j = 0
		}
		r.Bins[j] += b
	}
}

// older ages the row by one interval, losing some to the air evenly across ages.
func (r *Row) older(s System) {
	r.base += s.Interval()
	keep := math.Pow(1-s.Loss, s.Interval())
	for i := range r.Bins {
		r.Bins[i] *= keep
	}
}

// Saca is the state after one saca.
type Saca struct {
	Number  int
	Year    float64
	Drawn   float64 // litres drawn from the solera for bottling
	DrawAge float64 // their mean age, years
	Rows    []Row   // the solera first, then the criaderas
}

// Run founds a solera and works it for a number of sacas. Between sacas the wine ages and
// some is lost to the air; at a saca the share drawn from the solera is made up from the
// row above, and so on, with new wine into the top row, then each row is topped up to
// full with wine from the row above it.
func Run(s System, sacas int) ([]Saca, error) {
	if err := s.Validate(); err != nil {
		return nil, err
	}
	if sacas < 1 || sacas > 4000 {
		return nil, fmt.Errorf("work a solera for 1 to 4000 sacas, not %d", sacas)
	}
	rows := make([]Row, s.Scales)
	for i := range rows {
		rows[i] = Row{Bins: []float64{s.Volume}, base: s.StartAge}
	}
	var out []Saca
	for n := 1; n <= sacas; n++ {
		for i := range rows {
			rows[i].older(s)
		}
		drawn := rows[0].draw(s.Share)
		// each row is made up to full from the row above; the top from new wine
		for i := 0; i < s.Scales; i++ {
			want := s.Volume - rows[i].Volume()
			if want <= 0 {
				continue
			}
			if i+1 < s.Scales {
				above := rows[i+1]
				share := math.Min(1, want/above.Volume())
				rows[i].pour(rows[i+1].draw(share), s)
			} else {
				rows[i].pour(Row{Bins: []float64{want}, base: s.NewAge}, s)
			}
		}
		snap := Saca{Number: n, Year: float64(n) * s.Interval(), Drawn: drawn.Volume(), DrawAge: drawn.MeanAge(s)}
		for _, r := range rows {
			snap.Rows = append(snap.Rows, Row{Bins: append([]float64(nil), r.Bins...), base: r.base})
		}
		out = append(out, snap)
	}
	return out, nil
}
