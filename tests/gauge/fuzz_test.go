package gauge_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cask"
	"github.com/craftbyte-dev/crozeworks/gauge"
)

// FuzzDip gauges casks of any proportions the catalogue allows. Contents always lie
// between empty and the cask's volume, and the dip found for those contents gives them
// back.
func FuzzDip(f *testing.F) {
	f.Add(0.829, 0.58, 0.499, 0.3, 4, false)
	f.Add(1.12, 0.8, 0.656, 0.79, 0, true)
	f.Add(0.5, 0.5, 0.5, 0.0, 3, false)
	f.Add(0.829, 0.58, 0.499, 49.3, -94, false) // a sliver of a dip once read below empty
	f.Fuzz(func(t *testing.T, length, bilge, head, dip float64, shape int, standing bool) {
		c := cask.Cask{Length: length, Bilge: bilge, Head: head, Shape: cask.Shape(((shape % 5) + 5) % 5)}
		if c.Validate() != nil || length > 3 || bilge < 0.1 {
			return
		}
		pos := gauge.OnSide
		if standing {
			pos = gauge.OnHead
		}
		depth := gauge.Depth(c, pos)
		wet := math.Mod(math.Abs(dip), depth)
		if math.IsNaN(wet) {
			return
		}
		v, err := gauge.Contents(c, pos, wet)
		if err != nil {
			t.Fatalf("%+v at %v: %v", c, wet, err)
		}
		whole := c.Volume()
		if v < 0 || v > whole*1.001 {
			t.Fatalf("%+v at %v holds %v of %v", c, wet, v, whole)
		}
		back, err := gauge.WetFor(c, pos, math.Min(v, whole))
		if err != nil {
			t.Fatal(err)
		}
		again, _ := gauge.Contents(c, pos, back)
		if math.Abs(again-v) > 0.002*whole+0.01 {
			t.Fatalf("%+v: %v at %v, but %v at the dip found for it, %v", c, v, wet, again, back)
		}
	})
}
