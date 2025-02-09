// Package head plans the heads that close the ends of a cask.
//
// A head is a disc of a few oak boards dowelled edge to edge, cut to the diameter of the
// croze, the groove cut round the inside of the staves near each end, and bevelled on its
// rim so its thin edge springs into the groove. A cooper sets dividers by stepping them
// round the croze six times: a chord that steps round in six is the radius, so the
// dividers then strike the head's circle.
package head

import (
	"fmt"
	"math"
)

// Board is one board of a head, across the grain.
type Board struct {
	Width  float64 // metres, across the head
	Length float64 // the longest chord it spans, which is the board length to cut
	Area   float64 // m2 of head it makes
}

// Plan is a head made of boards.
type Plan struct {
	Diameter  float64 // of the head, which is the croze diameter
	Thickness float64
	Boards    []Board
	Dowels    []Dowel
}

// Dowel is a peg joining two boards: across the head from the centre at an offset along
// the joint, metres.
type Dowel struct {
	Joint  int     // the joint between board Joint and Joint+1, from 1
	Across float64 // distance of the joint from the head's centre line
	Along  float64 // distance of the dowel along the joint from the centre line across it
}

// Croze is the diameter of the croze groove: the inside diameter at the head and the
// groove's depth either side.
func Croze(insideHead, depth float64) float64 { return insideHead + 2*depth }

// Divider is the setting for dividers stepped six times round a croze to strike the head:
// the radius, which a hexagon's side always equals.
func Divider(diameter float64) float64 { return diameter / 2 }

// FromTape is a head's diameter from the croze's length measured round with a tape,
// metres.
func FromTape(circumference float64) float64 { return circumference / math.Pi }

// Make plans a head of n boards. The middle board is widened by a share over the others,
// since the widest boards are kept for the middle, where they are longest and least
// likely to split out.
func Make(diameter, thickness float64, n int, middle float64) (Plan, error) {
	switch {
	case !(diameter > 0.1) || diameter > 2:
		return Plan{}, fmt.Errorf("a head %.0f mm across is not a cask head", diameter*1000)
	case !(thickness > 0) || thickness > diameter/8:
		return Plan{}, fmt.Errorf("a head %.0f mm thick does not suit %.0f mm across", thickness*1000, diameter*1000)
	case n < 1 || n > 9:
		return Plan{}, fmt.Errorf("a head of %d boards: use 1 to 9", n)
	case middle < 1 || middle > 3:
		return Plan{}, fmt.Errorf("a middle board %.2f times the others is out of reason", middle)
	}
	// widths: the middle board (or the middle two of an even number) take the extra
	weights := make([]float64, n)
	sum := 0.0
	for i := range weights {
		weights[i] = 1
		if i == n/2 || (n%2 == 0 && i == n/2-1) {
			weights[i] = middle
		}
		sum += weights[i]
	}
	r := diameter / 2
	p := Plan{Diameter: diameter, Thickness: thickness}
	y := -r
	for i, w := range weights {
		width := diameter * w / sum
		a, b := y, y+width
		if i == n-1 {
			// the last board ends exactly at the rim, whatever the sum of widths rounds to
			b = r
		}
		// the longest chord of a board is at the edge nearest the centre
		near := 0.0
		if a > 0 {
			near = a
		} else if b < 0 {
			near = b
		}
		p.Boards = append(p.Boards, Board{
			Width:  width,
			Length: 2 * math.Sqrt(math.Max(0, (r-near)*(r+near))),
			Area:   strip(r, a, b),
		})
		if i < n-1 {
			// two dowels in each joint, at a third of the way from the middle to each end
			half := math.Sqrt(math.Max(0, (r-b)*(r+b)))
			p.Dowels = append(p.Dowels,
				Dowel{Joint: i + 1, Across: b, Along: -half / 1.5},
				Dowel{Joint: i + 1, Across: b, Along: half / 1.5})
		}
		y = b
	}
	return p, nil
}

// strip is the area of a circle of radius r between the chords at a and b, a < b.
func strip(r, a, b float64) float64 {
	F := func(y float64) float64 {
		y = math.Max(-r, math.Min(r, y))
		// (r-y)(r+y) is exactly zero at the rim; r*r-y*y fused into one multiply-add is not
		return y*math.Sqrt(math.Max(0, (r-y)*(r+y))) + r*r*math.Asin(y/r)
	}
	return F(b) - F(a)
}

// Oak is the volume of the head's boards, m3, before the bevel.
func (p Plan) Oak() float64 { return math.Pi * p.Diameter * p.Diameter / 4 * p.Thickness }

// Bevel is the angle the rim is cut to on each face, degrees from the face, leaving an
// edge of a given thickness to go into the croze across a given width of bevel.
func Bevel(thickness, edge, width float64) (float64, error) {
	if edge <= 0 || edge >= thickness {
		return 0, fmt.Errorf("an edge of %.1f mm must be thinner than the %.1f mm head", edge*1000, thickness*1000)
	}
	if width <= 0 {
		return 0, fmt.Errorf("the bevel needs a width")
	}
	return math.Atan((thickness-edge)/2/width) * 180 / math.Pi, nil
}
