package warehouse

import (
	"fmt"
	"sort"
)

// Change is a difference between two copies of a warehouse file.
type Change struct {
	Cask string
	Kind string // added, removed, moved, gauged, sampled or changed
	What string
}

// Diff lists what changed from one copy of a warehouse file to another: the casks filled
// or received, those emptied or sent away, those moved, gauged or sampled, and any whose
// fill details were corrected.
func Diff(before, after File) []Change {
	old := map[string]Cask{}
	for _, c := range before.Casks {
		old[c.ID] = c
	}
	var out []Change
	seen := map[string]bool{}
	for _, c := range after.Casks {
		seen[c.ID] = true
		o, ok := old[c.ID]
		if !ok {
			out = append(out, Change{c.ID, "added", fmt.Sprintf("a %s filled %s", c.Type.Name, c.Filled.Format(DateLayout))})
			continue
		}
		if o.At != c.At {
			out = append(out, Change{c.ID, "moved", fmt.Sprintf("from %s to %s", o.At, c.At)})
		}
		for _, g := range c.Gauges[min(len(o.Gauges), len(c.Gauges)):] {
			out = append(out, Change{c.ID, "gauged", fmt.Sprintf("%.1f l on %s", g.Volume, g.Date.Format(DateLayout))})
		}
		if len(c.Gauges) < len(o.Gauges) {
			out = append(out, Change{c.ID, "changed", fmt.Sprintf("%d gauges dropped", len(o.Gauges)-len(c.Gauges))})
		}
		for _, s := range c.Samples[min(len(o.Samples), len(c.Samples)):] {
			out = append(out, Change{c.ID, "sampled", fmt.Sprintf("%.2f l on %s", s.Volume, s.Date.Format(DateLayout))})
		}
		for _, d := range fillChanges(o, c) {
			out = append(out, Change{c.ID, "changed", d})
		}
	}
	for _, c := range before.Casks {
		if !seen[c.ID] {
			out = append(out, Change{c.ID, "removed", fmt.Sprintf("the %s filled %s", c.Type.Name, c.Filled.Format(DateLayout))})
		}
	}
	order := map[string]int{"added": 0, "removed": 1, "moved": 2, "gauged": 3, "sampled": 4, "changed": 5}
	sort.SliceStable(out, func(i, j int) bool {
		if order[out[i].Kind] != order[out[j].Kind] {
			return order[out[i].Kind] < order[out[j].Kind]
		}
		return out[i].Cask < out[j].Cask
	})
	return out
}

// fillChanges lists corrections to a cask's fill details.
func fillChanges(o, c Cask) []string {
	var out []string
	if o.Type.Name != c.Type.Name {
		out = append(out, fmt.Sprintf("size %s to %s", o.Type.Name, c.Type.Name))
	}
	if !o.Filled.Equal(c.Filled) {
		out = append(out, fmt.Sprintf("filled %s to %s", o.Filled.Format(DateLayout), c.Filled.Format(DateLayout)))
	}
	if o.Strength != c.Strength {
		out = append(out, fmt.Sprintf("strength %.1f%% to %.1f%%", o.Strength*100, c.Strength*100))
	}
	if o.Volume != c.Volume {
		out = append(out, fmt.Sprintf("fill %.1f l to %.1f l", o.Volume, c.Volume))
	}
	if o.Oak.Name != c.Oak.Name || o.Finish != c.Finish || o.Fill != c.Fill || o.Seasons != c.Seasons {
		out = append(out, "oak, finish, fill number or previous contents")
	}
	return out
}
