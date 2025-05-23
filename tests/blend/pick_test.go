package blend_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/blend"
)

var shelf = []blend.Part{
	{Name: "a", Litres: 200, Strength: 0.60, Age: 4000},
	{Name: "b", Litres: 190, Strength: 0.58, Age: 4400},
	{Name: "c", Litres: 480, Strength: 0.55, Age: 6000},
	{Name: "d", Litres: 230, Strength: 0.64, Age: 3700},
	{Name: "e", Litres: 210, Strength: 0.62, Age: 2500},
	{Name: "f", Litres: 120, Strength: 0.66, Age: 3660},
}

func names(c blend.Choice) string {
	var out []string
	for _, p := range c.Parts {
		out = append(out, p.Name)
	}
	return strings.Join(out, ",")
}

func TestPickTakesTheYoungestThatQualify(t *testing.T) {
	c, err := blend.Pick(shelf, blend.Want{Litres: 500, Age: 3652})
	if err != nil {
		t.Fatal(err)
	}
	if names(c) != "f,d,a" || c.Short || !c.InBand {
		t.Fatalf("got %s %+v", names(c), c)
	}
	if c.Result.Youngest < 3652 {
		t.Fatal("too young")
	}
}

func TestPickSwapsIntoTheBand(t *testing.T) {
	c, err := blend.Pick(shelf, blend.Want{Litres: 500, Age: 3652, Low: 0.57, High: 0.59})
	if err != nil {
		t.Fatal(err)
	}
	if !c.InBand || c.Short {
		t.Fatalf("got %s at %v", names(c), c.Result.Strength)
	}
	if c.Result.Strength < 0.57 || c.Result.Strength > 0.59 {
		t.Fatalf("strength %v", c.Result.Strength)
	}
}

func TestPickShortAndLimits(t *testing.T) {
	c, _ := blend.Pick(shelf, blend.Want{Litres: 5000, Age: 0})
	if !c.Short || len(c.Parts) != 6 {
		t.Fatalf("got %s short %v", names(c), c.Short)
	}
	c, _ = blend.Pick(shelf, blend.Want{Litres: 1000, Age: 0, Most: 2})
	if len(c.Parts) != 2 || !c.Short {
		t.Fatalf("two casks cannot make 1000 litres: %s", names(c))
	}
	c, _ = blend.Pick(shelf, blend.Want{Litres: 100, Age: 9000})
	if !c.Short || len(c.Parts) != 0 {
		t.Fatal("nothing old enough")
	}
	c, _ = blend.Pick(shelf, blend.Want{Litres: 500, Age: 3652, Low: 0.9, High: 0.95})
	if c.InBand {
		t.Fatal("no casks reach 90 percent")
	}
	if _, err := blend.Pick(shelf, blend.Want{}); err == nil {
		t.Fatal("no volume")
	}
	if _, err := blend.Pick(shelf, blend.Want{Litres: 1, Low: 0.6, High: 0.5}); err == nil {
		t.Fatal("band the wrong way")
	}
}
