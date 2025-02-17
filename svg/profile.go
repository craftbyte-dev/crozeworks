package svg

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/crozeworks/cask"
)

// Band is a hoop drawn on a cask: its middle's distance from the cask's middle and its
// width, metres.
type Band struct {
	At, Width float64
}

// Profile draws a cask lying on its side in section: the staves in oak brown, the heads
// set in from the stave ends, the hoops in iron grey and, when the level is not negative,
// the spirit inside filled to that wet dip from the bottom stave.
func Profile(title string, c cask.Cask, thickness, ends float64, hoops []Band, level float64) string {
	d := New(760, 520)
	d.Title(title)
	half := c.Length/2 + ends
	R := c.Bilge/2 + thickness
	// fit the cask into the drawing with a margin, the same scale both ways
	scale := math.Min(640/(2*half), 400/(2*R))
	cx, cy := 380.0, 280.0
	X := func(z float64) float64 { return cx + z*scale }
	Y := func(r float64) float64 { return cy - r*scale }
	const n = 80
	outer := func(z float64) float64 {
		a := math.Abs(z)
		if a <= c.Length/2 {
			return c.Radius(a) + thickness
		}
		// the chime runs on at the slope the stave had at the head
		edge := c.Length / 2
		slope := (c.Radius(edge-1e-4) - c.Radius(edge)) / 1e-4
		return c.Radius(edge) + thickness - slope*(a-edge)
	}
	if level >= 0 {
		var xs, ys []float64
		inner := c.Bilge / 2
		top := -inner + level
		for i := 0; i <= n; i++ {
			z := -c.Length/2 + c.Length*float64(i)/n
			r := c.Radius(z)
			xs = append(xs, X(z))
			// a slice the level does not reach stays dry: its fill closes on the bottom stave
			ys = append(ys, Y(math.Max(-r, math.Min(top, r))))
		}
		for i := n; i >= 0; i-- {
			z := -c.Length/2 + c.Length*float64(i)/n
			xs = append(xs, X(z))
			ys = append(ys, Y(-c.Radius(z)))
		}
		d.Poly(xs, ys, true, Style{Fill: "#d9a441", Stroke: "#b07d24", Width: 1})
	}
	oak := Style{Fill: "#a0703c", Stroke: "#5c3b1a", Width: 1}
	for _, side := range []float64{1, -1} {
		var xs, ys []float64
		for i := 0; i <= n; i++ {
			z := -half + 2*half*float64(i)/n
			xs = append(xs, X(z))
			ys = append(ys, Y(side*outer(z)))
		}
		for i := n; i >= 0; i-- {
			z := -half + 2*half*float64(i)/n
			r := c.Radius(math.Min(math.Abs(z), c.Length/2))
			if math.Abs(z) > c.Length/2 {
				r = outer(z) - thickness
			}
			xs = append(xs, X(z))
			ys = append(ys, Y(side*r))
		}
		d.Poly(xs, ys, true, oak)
	}
	headT := thickness
	for _, s := range []float64{-1, 1} {
		z := s * c.Length / 2
		x := X(z)
		if s < 0 {
			x -= headT * scale
		}
		d.Rect(x, Y(c.Head/2), headT*scale, c.Head*scale, Style{Fill: "#b98a52", Stroke: "#5c3b1a", Width: 1})
	}
	for _, h := range hoops {
		for _, s := range []float64{-1, 1} {
			z0, z1 := s*h.At-h.Width/2, s*h.At+h.Width/2
			for _, side := range []float64{1, -1} {
				xs := []float64{X(z0), X(z1), X(z1), X(z0)}
				ys := []float64{Y(side * outer(z0)), Y(side * outer(z1)), Y(side * (outer(z1) + 0.004)),
					Y(side * (outer(z0) + 0.004))}
				d.Poly(xs, ys, true, Style{Fill: "#555555", Stroke: "#222222", Width: 0.5})
			}
		}
	}
	// the bung hole at the top of the bilge
	d.Rect(X(-0.02), Y(R)-1, 0.04*scale, thickness*scale+2, Style{Fill: "#fbf8f2"})
	d.Text(cx, 500, "middle", fmt.Sprintf("%.0f mm inside, %.0f mm bilge, %.0f mm head, %s",
		c.Length*1000, c.Bilge*1000, c.Head*1000, c.Shape))
	return d.String()
}
