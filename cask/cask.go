// Package cask describes the inside of a cask and how its radius changes from head to
// bilge.
//
// A cask is gauged by three inside measures: its length between the heads, its diameter
// at the bilge (the bulge in the middle, under the bung) and its diameter at the heads.
// How the staves curve between them is not measured but judged, and the old gaugers
// sorted casks into four varieties by how full their sides looked: the middle of a
// spheroid, the middle of a parabolic spindle, two frustums of a paraboloid and two
// frustums of a cone, from the fullest to the flattest. A fifth profile here is a
// circular arc, which is what a stave of even stiffness bent over its middle takes.
package cask

import (
	"fmt"
	"math"
	"strings"
)

// Shape is how a cask's side curves from the bilge to the heads.
type Shape int

const (
	Spheroid Shape = iota
	Spindle
	Paraboloid
	Cone
	Arc
)

var shapeNames = [...]string{"spheroid", "spindle", "paraboloid", "cone", "arc"}

func (s Shape) String() string {
	if s < 0 || int(s) >= len(shapeNames) {
		return fmt.Sprintf("Shape(%d)", int(s))
	}
	return shapeNames[s]
}

// Shapes lists every shape, fullest first.
func Shapes() []Shape { return []Shape{Spheroid, Arc, Spindle, Paraboloid, Cone} }

// ShapeNamed reads a shape by name, or by the old gaugers' variety number.
func ShapeNamed(name string) (Shape, error) {
	n := strings.ToLower(strings.TrimSpace(name))
	switch n {
	case "1", "first":
		return Spheroid, nil
	case "2", "second", "parabolic spindle":
		return Spindle, nil
	case "3", "third":
		return Paraboloid, nil
	case "4", "fourth", "frustum", "frustums":
		return Cone, nil
	case "circle", "circular":
		return Arc, nil
	}
	for i, s := range shapeNames {
		if n == s {
			return Shape(i), nil
		}
	}
	return 0, fmt.Errorf("no cask shape %q: use spheroid, spindle, paraboloid, cone or arc", name)
}

// Cask is the inside of a cask, in metres.
type Cask struct {
	Name   string
	Length float64 // inside, head to head
	Bilge  float64 // inside diameter at the bung
	Head   float64 // inside diameter at the heads, in the croze
	Shape  Shape
}

// Validate refuses a cask that cannot be built.
func (c Cask) Validate() error {
	switch {
	case !(c.Length > 0):
		return fmt.Errorf("a cask needs a length")
	case !(c.Bilge > 0):
		return fmt.Errorf("a cask needs a bilge diameter")
	case !(c.Head > 0):
		return fmt.Errorf("a cask needs a head diameter")
	case c.Head > c.Bilge:
		return fmt.Errorf("the head (%.0f mm) is wider than the bilge (%.0f mm)", c.Head*1000, c.Bilge*1000)
	case c.Bilge/c.Head > 1.6:
		return fmt.Errorf("a bilge %.2f times the head is more bow than oak staves take", c.Bilge/c.Head)
	case c.Length/c.Bilge > 4 || c.Length/c.Bilge < 0.5:
		return fmt.Errorf("a length %.2f times the bilge is not a cask's proportion", c.Length/c.Bilge)
	case c.Shape < Spheroid || c.Shape > Arc:
		return fmt.Errorf("unknown shape %v", c.Shape)
	}
	return nil
}

// Radius is the inside radius at a distance z from the middle, along the axis. Beyond
// the heads it is zero.
func (c Cask) Radius(z float64) float64 {
	half := c.Length / 2
	if math.Abs(z) > half+1e-12 {
		return 0
	}
	R, r := c.Bilge/2, c.Head/2
	u := math.Min(1, math.Abs(z)/half)
	switch c.Shape {
	case Spheroid:
		return math.Sqrt(R*R - (R*R-r*r)*u*u)
	case Spindle:
		return R - (R-r)*u*u
	case Paraboloid:
		return math.Sqrt(R*R - (R*R-r*r)*u)
	case Cone:
		return R - (R-r)*u
	case Arc:
		h := R - r
		if h == 0 {
			return R
		}
		rc := (h*h + half*half) / (2 * h)
		return R - rc + math.Sqrt(math.Max(0, rc*rc-z*z))
	}
	return 0
}

// Bow is the curvature radius of the stave profile at the bilge, metres: how sharply the
// staves are bent where they bend most. A cone has none at the bilge but a kink, and is
// reported as infinite.
func (c Cask) Bow() float64 {
	R, r := c.Bilge/2, c.Head/2
	half := c.Length / 2
	h := R - r
	if h == 0 {
		return math.Inf(1)
	}
	switch c.Shape {
	case Spheroid:
		// the side is an ellipse r2/R2 + z2/b2 = 1 through the heads, curved most gently
		// at the bilge, where its radius of curvature is b2/R
		b2 := half * half * R * R / (R*R - r*r) // squared semi-axis along z
		return b2 / R
	case Spindle:
		return half * half / (2 * h)
	case Arc:
		return (h*h + half*half) / (2 * h)
	}
	return math.Inf(1)
}
