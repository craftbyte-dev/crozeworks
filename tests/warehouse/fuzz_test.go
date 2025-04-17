package warehouse_test

import (
	"bytes"
	"math"
	"os"
	"testing"

	"github.com/craftbyte-dev/crozeworks/warehouse"
)

// FuzzParse feeds the warehouse reader any bytes at all. It must never panic, and a file
// it accepts must keep every promise the reader makes about it.
func FuzzParse(f *testing.F) {
	for _, path := range []string{"../../examples/kilnbrae.json", "../../examples/hollow-fork.json"} {
		raw, err := os.ReadFile(path)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(raw)
	}
	for _, s := range []string{`{"name": "x"}`, `{"name": "x", "casks": [{"id": "a", "type": "barrel",
	  "filled": "2020-01-01", "strength": "60%", "gauges": [{"date": "2021-01-01", "wet": "300 mm"}]}]}`,
		`{"name": "x", "floors": 0}`, `[]`, `{"name": "x", "casks": null}`} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		w, err := warehouse.Parse(bytes.NewReader(raw))
		if err != nil {
			return
		}
		if w.Name == "" || w.Floors < 1 || w.Floors > 12 {
			t.Fatalf("accepted a warehouse %q of %d floors", w.Name, w.Floors)
		}
		seen := map[string]bool{}
		places := map[warehouse.Position]bool{}
		for _, c := range w.Casks {
			if c.ID == "" || seen[c.ID] {
				t.Fatalf("accepted cask id %q twice or empty", c.ID)
			}
			seen[c.ID] = true
			if !(c.Volume > 0) || c.Volume > c.Type.Volume()*(1+warehouse.Tolerance) || math.IsNaN(c.Strength) ||
				c.Strength < 0 || c.Strength > 1 || c.Fill < 1 {
				t.Fatalf("accepted cask %+v", c)
			}
			if c.At.Placed() {
				if places[c.At] || c.At.Floor >= w.Floors || c.At.Tier < 1 || c.At.Position < 1 {
					t.Fatalf("accepted place %v", c.At)
				}
				places[c.At] = true
			}
			prev := c.Filled
			for _, g := range c.Gauges {
				if !g.Date.After(prev) || g.Volume < 0 || g.Volume > c.Type.Volume()*(1+warehouse.Tolerance) {
					t.Fatalf("accepted gauge %+v after %v", g, prev)
				}
				prev = g.Date
			}
		}
	})
}
