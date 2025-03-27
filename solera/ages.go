package solera

import "math"

// Steady is the mean age of the wine drawn from a long settled solera, years, when none
// is lost to the air: each scale adds the interval over the share drawn to the age of
// what passes through it, so the new wine's age gains that once for every scale.
// Losses make the rows above draw a little more and the wine a little younger.
func Steady(s System) float64 {
	return s.NewAge + float64(s.Scales)*s.Interval()/s.Share
}

// Quantile is the age below which a share of a row's wine lies, years: Quantile(s, 0.5) is
// the median age.
func (r Row) Quantile(s System, q float64) float64 {
	total := r.Volume()
	if total == 0 || len(r.Bins) == 0 {
		return 0
	}
	q = math.Max(0, math.Min(1, q))
	run := 0.0
	for i, b := range r.Bins {
		run += b
		if run >= q*total-1e-9 {
			return r.age(i, s)
		}
	}
	return r.age(len(r.Bins)-1, s)
}

// Older is the share of a row's wine at least some years old.
func (r Row) Older(s System, years float64) float64 {
	total := r.Volume()
	if total == 0 {
		return 0
	}
	old := 0.0
	for i, b := range r.Bins {
		if r.age(i, s) >= years-1e-9 {
			old += b
		}
	}
	return old / total
}

// Oldest is the age of the oldest wine making up at least a share of the row, years:
// a solera's founding wine never quite runs out, but after long enough there is too
// little of it to count.
func (r Row) Oldest(s System, share float64) float64 {
	total := r.Volume()
	run := 0.0
	for i := len(r.Bins) - 1; i >= 0; i-- {
		run += r.Bins[i]
		if total > 0 && run >= share*total {
			return r.age(i, s)
		}
	}
	return 0
}

// Settled is the first saca from which the wine drawn stays within a share of its steady
// age, and whether the run got there.
func Settled(sacas []Saca, s System, within float64) (int, bool) {
	steady := Steady(s)
	at := 0
	for i, sc := range sacas {
		if math.Abs(sc.DrawAge-steady) > within*steady {
			at = i + 1
		}
	}
	if at >= len(sacas) {
		return 0, false
	}
	return sacas[at].Number, true
}

// Founding is the share of the solera's founding wine still in the solera row after a
// number of sacas.
func Founding(s System, sacas int) float64 {
	// the founding wine in each row is drawn down a share at every saca, and the rows above
	// pass their own founding wine down; this counts it through the run itself
	run, err := Run(s, sacas)
	if err != nil || len(run) == 0 {
		return 0
	}
	r := run[len(run)-1].Rows[0]
	founding := s.StartAge + float64(sacas)*s.Interval()
	return r.Older(s, founding)
}
