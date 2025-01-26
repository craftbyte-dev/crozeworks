package gauge

import (
	"fmt"
	"math"
	"strings"

	"github.com/craftbyte-dev/crozeworks/cask"
)

// Position is how a cask stands when it is dipped.
type Position int

const (
	// OnSide is a cask lying bung up, dipped at the bung.
	OnSide Position = iota
	// OnHead is a cask standing on a head, as on a pallet, dipped through a hole bored
	// in the top head.
	OnHead
)

func (p Position) String() string {
	if p == OnHead {
		return "on its head"
	}
	return "on its side"
}

// PositionNamed reads a position: side, lying, bung, head, standing or pallet.
func PositionNamed(name string) (Position, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "side", "lying", "bung", "bung up", "rack", "racked":
		return OnSide, nil
	case "head", "standing", "upright", "end", "pallet", "palletised":
		return OnHead, nil
	}
	return 0, fmt.Errorf("no cask position %q: a cask lies on its side or stands on its head", name)
}

// Standing is the contents of a cask standing on a head with a wet dip measured up the
// axis from the inside of the bottom head, litres.
func Standing(c cask.Cask, wet float64) (float64, error) {
	if err := check(c, wet, c.Length); err != nil {
		return 0, err
	}
	if wet == 0 {
		return 0, nil
	}
	bottom := -c.Length / 2
	return integrate(func(z float64) float64 {
		r := c.Radius(z)
		return math.Pi * r * r
	}, bottom, bottom+wet) * 1000, nil
}

// Depth is the deepest dip a cask can take in a position: its bilge lying, its length
// standing.
func Depth(c cask.Cask, p Position) float64 {
	if p == OnHead {
		return c.Length
	}
	return c.Bilge
}

// Contents is a cask's contents from a wet dip in either position, litres.
func Contents(c cask.Cask, p Position, wet float64) (float64, error) {
	if p == OnHead {
		return Standing(c, wet)
	}
	return Lying(c, wet)
}

// Gauge is the result of dipping a cask.
type Gauge struct {
	Contents float64 // litres
	Ullage   float64 // litres of air space
	Full     float64 // share of the cask filled, 0 to 1
}

// Dip gauges a cask from a wet dip: what is in it, what room is left and how full it is.
func Dip(c cask.Cask, p Position, wet float64) (Gauge, error) {
	v, err := Contents(c, p, wet)
	if err != nil {
		return Gauge{}, err
	}
	whole := c.Volume()
	v = math.Min(v, whole)
	return Gauge{Contents: v, Ullage: whole - v, Full: v / whole}, nil
}
