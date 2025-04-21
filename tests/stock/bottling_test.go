package stock_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/stock"
	"github.com/craftbyte-dev/crozeworks/units"
)

func TestPlanTwelveYearOld(t *testing.T) {
	f := load(t)
	b := stock.Bottling{Age: 12 * units.Year, Strength: 0.46, Bottle: 0.7}
	plan, err := stock.Plan(f, on, b)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan) != 14 {
		t.Fatalf("got %d", len(plan))
	}
	for i, r := range plan {
		if i > 0 && r.On.Before(plan[i-1].On) {
			t.Fatal("not in date order")
		}
		if r.On.Before(on) {
			t.Fatal("ready before the plan starts")
		}
		if r.Age() < 12*units.Year-1 {
			t.Fatalf("%s bottled at %s", r.Cask.ID, units.Age(r.Age()))
		}
		if r.Bottles <= 0 || r.Water <= 0 {
			t.Fatalf("%s: %+v", r.Cask.ID, r)
		}
	}
	if plan[0].Cask.ID != "KB-0412" || !plan[0].On.Equal(on) {
		t.Fatalf("the old butts are ready now: %+v", plan[0].Cask.ID)
	}
	last := plan[len(plan)-1]
	if last.Cask.ID != "KB-2001" || last.On.Year() != 2036 {
		t.Fatalf("the octave of 2024 comes of age in 2036: %s %v", last.Cask.ID, last.On)
	}
	if b.Years() != "12 years" {
		t.Fatal(b.Years())
	}
}

func TestPlanBottlesWeakSpiritAsItIs(t *testing.T) {
	f := load(t)
	plan, err := stock.Plan(f, on, stock.Bottling{Age: 0, Strength: 0.7, Bottle: 0.7})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range plan {
		if r.Water != 0 {
			t.Fatalf("%s needs no water at 70%%", r.Cask.ID)
		}
	}
}

func TestByYear(t *testing.T) {
	f := load(t)
	plan, _ := stock.Plan(f, on, stock.Bottling{Age: 10 * units.Year, Strength: 0.46, Bottle: 0.7})
	years := stock.ByYear(plan)
	casks := 0
	for i, y := range years {
		casks += y.Casks
		if i > 0 && y.Year <= years[i-1].Year {
			t.Fatal("years out of order")
		}
	}
	if casks != 14 || years[0].Year != 2025 || years[0].Casks != 7 {
		t.Fatalf("got %+v", years)
	}
}

func TestPlanMistakes(t *testing.T) {
	f := load(t)
	cases := []struct {
		b    stock.Bottling
		want string
	}{
		{stock.Bottling{Age: -1, Strength: 0.4, Bottle: 0.7}, "negative"},
		{stock.Bottling{Strength: 0, Bottle: 0.7}, "bottling strength"},
		{stock.Bottling{Strength: 0.4}, "bottle needs a size"},
	}
	for _, c := range cases {
		if _, err := stock.Plan(f, on, c.b); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%+v: got %v", c.b, err)
		}
	}
}
