package warehouse

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// Event is something that happened to a cask.
type Event struct {
	Date time.Time
	Cask string
	Kind string // filled, gauged, sampled or moved
	What string
}

// Events lists what happened to a cask, oldest first.
func (c Cask) Events() []Event {
	ev := []Event{{Date: c.Filled, Cask: c.ID, Kind: "filled",
		What: fmt.Sprintf("%.1f l at %.1f%% into a %s", c.Volume, c.Strength*100, describeFill(c))}}
	for _, g := range c.Gauges {
		what := fmt.Sprintf("%.1f l", g.Volume)
		if g.Strength > 0 {
			what += fmt.Sprintf(" at %.1f%%", g.Strength*100)
		}
		ev = append(ev, Event{Date: g.Date, Cask: c.ID, Kind: "gauged", What: what})
	}
	for _, s := range c.Samples {
		ev = append(ev, Event{Date: s.Date, Cask: c.ID, Kind: "sampled", What: fmt.Sprintf("%.2f l drawn", s.Volume)})
	}
	for i, m := range c.Moves {
		to := c.At
		if i+1 < len(c.Moves) {
			to = c.Moves[i+1].From
		}
		ev = append(ev, Event{Date: m.Date, Cask: c.ID, Kind: "moved", What: fmt.Sprintf("from %s to %s", m.From, to)})
	}
	sort.SliceStable(ev, func(i, j int) bool { return ev[i].Date.Before(ev[j].Date) })
	return ev
}

func describeFill(c Cask) string {
	if c.Fill == 1 {
		return "new " + c.Type.Name
	}
	return fmt.Sprintf("%s on its fill %d, ex %s", c.Type.Name, c.Fill, c.Seasons)
}

// History lists what happened in a warehouse between two dates, inclusive, oldest first.
// A zero date leaves that end open; kinds, when given, keep only those kinds.
func (f File) History(from, until time.Time, kinds ...string) []Event {
	keep := map[string]bool{}
	for _, k := range kinds {
		keep[strings.ToLower(k)] = true
	}
	var out []Event
	for _, c := range f.Casks {
		for _, e := range c.Events() {
			if (!from.IsZero() && e.Date.Before(from)) || (!until.IsZero() && e.Date.After(until)) {
				continue
			}
			if len(keep) > 0 && !keep[e.Kind] {
				continue
			}
			out = append(out, e)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Date.Before(out[j].Date) })
	return out
}
