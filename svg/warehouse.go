package svg

import (
	"fmt"
	"sort"
)

// Mark is a cask drawn on a warehouse map.
type Mark struct {
	Rick     string
	Tier     int
	Position int
	Label    string
	Band     int // which legend key colours it
}

// FloorPlan is the casks on one floor.
type FloorPlan struct {
	Floor int
	Marks []Mark
}

// Key is one entry of a map's legend.
type Key struct {
	Name, Colour string
}

// Map draws a warehouse floor by floor, top floor first as a section would show it. Each
// rick is a block of its places along and its tiers up, each cask a circle coloured by its
// band and labelled.
func Map(title string, floors []FloorPlan, bands []Key) string {
	const cell, gap, left, top = 26.0, 30.0, 70.0, 60.0
	sort.Slice(floors, func(i, j int) bool { return floors[i].Floor > floors[j].Floor })
	// lay each floor's ricks out side by side, sized by their largest place and tier
	type block struct {
		rick         string
		places, high int
		x            float64
	}
	layouts := make([][]block, len(floors))
	width, height := 0.0, top
	heights := make([]float64, len(floors))
	for i, fl := range floors {
		size := map[string]*block{}
		var order []string
		for _, m := range fl.Marks {
			b, ok := size[m.Rick]
			if !ok {
				b = &block{rick: m.Rick}
				size[m.Rick] = b
				order = append(order, m.Rick)
			}
			b.places = max(b.places, m.Position)
			b.high = max(b.high, m.Tier)
		}
		sort.Strings(order)
		x := left
		tallest := 1
		for _, r := range order {
			b := size[r]
			b.x = x
			layouts[i] = append(layouts[i], *b)
			x += float64(b.places)*cell + gap
			tallest = max(tallest, b.high)
		}
		width = max(width, x)
		heights[i] = float64(tallest)*cell + 50
		height += heights[i]
	}
	width = max(width+200, 480)
	d := New(width, height+20)
	d.Title(title)
	y := top
	for i, fl := range floors {
		d.Text(16, y+20, "start", fmt.Sprintf("floor %d", fl.Floor))
		at := map[string]block{}
		for _, b := range layouts[i] {
			at[b.rick] = b
			h := float64(b.high) * cell
			d.Rect(b.x-3, y+heights[i]-30-h-3, float64(b.places)*cell+6, h+6, Style{Stroke: "#b8a98f", Width: 1, Fill: "#f1ead9"})
			d.Text(b.x+float64(b.places)*cell/2, y+heights[i]-12, "middle", "rick "+b.rick)
		}
		for _, m := range fl.Marks {
			b := at[m.Rick]
			cx := b.x + (float64(m.Position)-0.5)*cell
			cy := y + heights[i] - 30 - (float64(m.Tier)-0.5)*cell
			colour := "#999999"
			if m.Band >= 0 && m.Band < len(bands) {
				colour = bands[m.Band].Colour
			}
			d.Circle(cx, cy, cell/2-2, Style{Fill: colour, Stroke: "#3b2a1a", Width: 1})
			d.Text(cx, cy+4, "middle", m.Label)
		}
		if len(fl.Marks) == 0 {
			d.Text(left, y+heights[i]-30, "start", "empty")
		}
		y += heights[i]
	}
	for i, b := range bands {
		ly := top + float64(i)*20
		d.Circle(width-170, ly, 7, Style{Fill: b.Colour, Stroke: "#3b2a1a", Width: 1})
		d.Text(width-156, ly+4, "start", b.Name)
	}
	return d.String()
}
