package strength_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/crozeworks/strength"
)

// FuzzParse feeds the strength reader anything at all. A strength it accepts lies from
// none to all alcohol, and reads back from every scale it can be written on.
func FuzzParse(f *testing.F) {
	for _, s := range []string{"63.5%", "125 proof", "100 uk proof", "11 o.p.", "30 u.p.", "40% vol", "abv",
		"1e2 %", "-0 %", "200 proof", "57.15 sikes", "  46 %ABV ", "%", "9 o.p.."} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, text string) {
		abv, err := strength.Parse(text)
		if err != nil {
			return
		}
		if math.IsNaN(abv) || abv < 0 || abv > 1 {
			t.Fatalf("%q read as %v", text, abv)
		}
		for _, scale := range []strength.Scale{strength.US, strength.UK} {
			w, err := strength.Write(abv, scale)
			if err != nil {
				t.Fatal(err)
			}
			back, err := strength.Parse(w)
			if err != nil {
				// a strength just under 100 percent may round up past it when written
				if abv > 0.999 {
					continue
				}
				t.Fatalf("%q written as %q does not read back: %v", text, w, err)
			}
			if math.Abs(back-abv) > 0.001 {
				t.Fatalf("%q written as %q read back as %v", text, w, back)
			}
		}
	})
}
