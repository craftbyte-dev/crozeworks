package warehouse

import (
	"fmt"
	"sort"
	"time"
)

// Layout is how a warehouse's floors are racked: ricks on each floor, tiers in each rick
// and places along each tier. Ricks are named A, B, C and so on, or 1, 2, 3 when numbered.
type Layout struct {
	Ricks, Tiers, Places int
	Numbered             bool
}

// MaxTiers is how high each kind of store stacks.
var MaxTiers = map[string]int{"dunnage": 3, "racked": 12, "palletised": 6, "rickhouse": 3, "solera": 4}

// Validate refuses a layout that does not fit the store.
func (l Layout) Validate(f File) error {
	switch {
	case l.Ricks < 1 || l.Ricks > 200:
		return fmt.Errorf("%d ricks a floor: give 1 to 200", l.Ricks)
	case l.Places < 1 || l.Places > 500:
		return fmt.Errorf("%d places a tier: give 1 to 500", l.Places)
	case l.Tiers < 1:
		return fmt.Errorf("a rick needs at least one tier")
	}
	if most, ok := MaxTiers[f.Store.Name]; ok && l.Tiers > most {
		return fmt.Errorf("a %s store stacks %d high, not %d", f.Store.Name, most, l.Tiers)
	}
	return nil
}

// rick names the rick at an index from 0.
func (l Layout) rick(i int) string {
	if l.Numbered {
		return fmt.Sprint(i + 1)
	}
	name := ""
	for i++; i > 0; i = (i - 1) / 26 {
		name = string(rune('A'+(i-1)%26)) + name
	}
	return name
}

// Room is how full a warehouse is.
type Room struct {
	Capacity, Used int
	ByFloor        []int               // casks on each floor
	Outside        []string            // casks placed outside the layout
	Suggest        map[string]Position // a free place for each cask with none
	Unplaced       int                 // casks with no place that found none free
}

// Free is the places left.
func (r Room) Free() int { return r.Capacity - r.Used }

// Measure works out how full a warehouse is on a date by a layout, and finds free places
// for the casks filled by then with none: the lowest floor first, the bottom tier first,
// so new casks go where they are easiest to reach and coolest.
func Measure(f File, l Layout, on time.Time) (Room, error) {
	if err := l.Validate(f); err != nil {
		return Room{}, err
	}
	ricks := map[string]bool{}
	for i := 0; i < l.Ricks; i++ {
		ricks[l.rick(i)] = true
	}
	r := Room{Capacity: f.Floors * l.Ricks * l.Tiers * l.Places, ByFloor: make([]int, f.Floors),
		Suggest: map[string]Position{}}
	taken := map[Position]bool{}
	var waiting []Cask
	for _, c := range f.Casks {
		if c.Filled.After(on) {
			continue
		}
		at := c.PlaceOn(on)
		if !at.Placed() {
			waiting = append(waiting, c)
			continue
		}
		if !ricks[at.Rick] || at.Tier > l.Tiers || at.Position > l.Places {
			r.Outside = append(r.Outside, c.ID)
			continue
		}
		taken[at] = true
		r.Used++
		r.ByFloor[at.Floor]++
	}
	sort.SliceStable(waiting, func(i, j int) bool { return waiting[i].Filled.Before(waiting[j].Filled) })
	next := 0
	for _, c := range waiting {
		found := false
		for ; next < r.Capacity && !found; next++ {
			p := l.position(next, f.Floors)
			if !taken[p] {
				r.Suggest[c.ID] = p
				taken[p] = true
				found = true
			}
		}
		if !found {
			r.Unplaced++
		}
	}
	return r, nil
}

// position is the place at an index counting floor by floor from the ground, tier by
// tier from the bottom, rick by rick and along each tier.
func (l Layout) position(i, floors int) Position {
	perTier := l.Ricks * l.Places
	perFloor := perTier * l.Tiers
	floor := i / perFloor
	in := i % perFloor
	tier := in / perTier
	in %= perTier
	return Position{Floor: floor, Rick: l.rick(in / l.Places), Tier: tier + 1, Position: in%l.Places + 1}
}
