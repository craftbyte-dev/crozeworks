package climate

import (
	"fmt"
	"math"
	"strings"
)

// Store is a kind of warehouse.
type Store struct {
	Name string
	// Damping is the share of the outside swing about the year's mean that gets inside.
	Damping float64
	// PerFloor is how much warmer each floor up is, C, before the summer adds to it.
	PerFloor float64
	// Stack is how much more of the outside warmth above the mean each floor up gets,
	// the heat that rises in a tall store in summer.
	Stack float64
	// Floors is how many floors such a store usually has.
	Floors int
}

var stores = []Store{
	{Name: "dunnage", Damping: 0.45, PerFloor: 0.3, Stack: 0.02, Floors: 3},
	{Name: "racked", Damping: 0.75, PerFloor: 0.6, Stack: 0.06, Floors: 7},
	{Name: "palletised", Damping: 0.6, PerFloor: 0.2, Stack: 0.02, Floors: 1},
	{Name: "rickhouse", Damping: 0.9, PerFloor: 0.9, Stack: 0.1, Floors: 7},
	{Name: "solera", Damping: 0.55, PerFloor: 0.4, Stack: 0.03, Floors: 4},
}

// StoreNamed finds a kind of warehouse: dunnage, racked, palletised, rickhouse or solera
// (a bodega).
func StoreNamed(name string) (Store, error) {
	n := strings.ToLower(strings.TrimSpace(name))
	if n == "bodega" {
		n = "solera"
	}
	for _, s := range stores {
		if s.Name == n {
			return s, nil
		}
	}
	return Store{}, fmt.Errorf("no kind of warehouse %q: use dunnage, racked, palletised, rickhouse or solera", name)
}

// Stores lists the kinds of warehouse.
func Stores() []Store { return append([]Store(nil), stores...) }

// Air is the temperature and humidity at a place in a store.
type Air struct {
	Temp, Humidity float64
}

// Inside is the air on a floor of a store, from the ground floor as 0, on a day of the
// year. The air inside carries the same water as outside, so warming it lowers its
// relative humidity.
func (s Store) Inside(y Year, floor int, day float64) Air {
	t, h := y.At(day)
	mean := y.Mean()
	in := mean + s.Damping*(t-mean)
	if floor > 0 {
		in += float64(floor) * (s.PerFloor + s.Stack*math.Max(0, t-mean))
	}
	// dunnage earth floors hold the damp in, so the humidity is pulled towards saturated
	if s.Name == "dunnage" {
		h = h + 0.3*(0.95-h)
	}
	rh := h * WaterVapour(t) / WaterVapour(in)
	return Air{Temp: in, Humidity: math.Max(0.1, math.Min(0.99, rh))}
}

// Range is the coldest and warmest a floor gets over the year, from daily means.
func (s Store) Range(y Year, floor int) (lo, hi float64) {
	lo, hi = math.Inf(1), math.Inf(-1)
	for d := 0; d < 365; d++ {
		a := s.Inside(y, floor, float64(d))
		lo, hi = math.Min(lo, a.Temp), math.Max(hi, a.Temp)
	}
	return lo, hi
}
