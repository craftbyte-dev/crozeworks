// Package lint looks over a warehouse file for what reads but is worth a second look: a
// cask of an oak that leaks, a fill far from the usual strength, a cask stacked higher
// than its store allows, a regauge long overdue, a gauge that went up.
package lint

import (
	"fmt"
	"sort"
	"time"

	"github.com/craftbyte-dev/crozeworks/warehouse"
)

// Level is how much a finding matters.
type Level int

const (
	// Note is worth knowing.
	Note Level = iota
	// Warning wants putting right.
	Warning
)

func (l Level) String() string {
	if l == Warning {
		return "warning"
	}
	return "note"
}

// Finding is one thing found.
type Finding struct {
	Level   Level
	Cask    string // empty for the warehouse as a whole
	Message string
}

// Rules are the limits the checks use.
type Rules struct {
	Overdue  float64 // days without a gauge before a regauge is due
	LowFill  float64 // share of the cask below which a fill leaves too much air
	MaxFill  int     // fill number past which a cask is tired
	StrongAt float64 // strength above which a fill is unusual
	WeakAt   float64 // strength below which a fill is unusual
}

// DefaultRules are the usual limits.
var DefaultRules = Rules{Overdue: 5 * 365.25, LowFill: 0.9, MaxFill: 4, StrongAt: 0.75, WeakAt: 0.5}

// tiers is how high casks may stand in each kind of store.
var tiers = map[string]int{"dunnage": 3, "racked": 12, "palletised": 6, "rickhouse": 3, "solera": 4}

// usual is what each previous contents is usually held in.
var usual = map[string][]string{
	"bourbon": {"barrel", "hogshead", "quarter"},
	"sherry":  {"butt", "puncheon", "hogshead", "octave", "quarter"},
	"port":    {"pipe", "hogshead"},
	"madeira": {"drum"},
	"wine":    {"barrique", "piece", "hogshead"},
}

// Check looks over a warehouse file on a date.
func Check(f warehouse.File, on time.Time, r Rules) []Finding {
	var out []Finding
	add := func(l Level, cask, format string, a ...any) {
		out = append(out, Finding{Level: l, Cask: cask, Message: fmt.Sprintf(format, a...)})
	}
	unplaced := 0
	for _, c := range f.Casks {
		if !c.Oak.Tight {
			add(Warning, c.ID, "%s oak will not hold spirit", c.Oak.Name)
		}
		if c.Strength > r.StrongAt {
			add(Note, c.ID, "filled at %.1f%%, stronger than usual", c.Strength*100)
		}
		if c.Strength < r.WeakAt {
			add(Note, c.ID, "filled at %.1f%%, weaker than usual", c.Strength*100)
		}
		if share := c.Volume / c.Type.Volume(); share < r.LowFill {
			add(Note, c.ID, "filled to %.0f%% of the %s, leaving a lot of air", share*100, c.Type.Name)
		}
		if c.Fill > r.MaxFill {
			add(Note, c.ID, "on its fill %d, the oak has little left to give", c.Fill)
		}
		if sizes, ok := usual[c.Seasons]; ok && !contains(sizes, c.Type.Name) {
			add(Note, c.ID, "a %s that held %s is unusual", c.Type.Name, c.Seasons)
		}
		if !c.At.Placed() {
			unplaced++
		} else if most, ok := tiers[f.Store.Name]; ok && c.At.Tier > most {
			add(Warning, c.ID, "on tier %d of a %s store, which stacks %d high", c.At.Tier, f.Store.Name, most)
		}
		if c.Filled.After(on) {
			continue
		}
		last := c.Filled
		if g, ok := c.Latest(on); ok {
			last = g.Date
		}
		if since := on.Sub(last).Hours() / 24; since > r.Overdue {
			add(Note, c.ID, "not gauged for %.0f years", since/365.25)
		}
		prevVol, prevStr := c.Volume, c.Strength
		for _, g := range c.Gauges {
			if g.Date.After(on) {
				break
			}
			if g.Volume > prevVol+0.5 {
				add(Warning, c.ID, "gauged at %.1f l on %s, more than the %.1f l before", g.Volume,
					g.Date.Format(warehouse.DateLayout), prevVol)
			}
			if g.Strength > 0 && f.Store.Name == "dunnage" && g.Strength > prevStr+0.002 {
				add(Note, c.ID, "strength rose to %.1f%% by %s, odd in a damp dunnage store", g.Strength*100,
					g.Date.Format(warehouse.DateLayout))
			}
			prevVol = g.Volume
			if g.Strength > 0 {
				prevStr = g.Strength
			}
		}
	}
	if unplaced > 0 {
		add(Note, "", "%d casks have no place in the warehouse", unplaced)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Level != out[j].Level {
			return out[i].Level > out[j].Level
		}
		return out[i].Cask < out[j].Cask
	})
	return out
}

// Warnings counts the warnings among findings.
func Warnings(fs []Finding) int {
	n := 0
	for _, f := range fs {
		if f.Level == Warning {
			n++
		}
	}
	return n
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
