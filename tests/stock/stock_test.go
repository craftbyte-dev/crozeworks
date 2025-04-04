package stock_test

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/crozeworks/stock"
	"github.com/craftbyte-dev/crozeworks/warehouse"
)

var on = time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)

func load(t *testing.T) warehouse.File {
	t.Helper()
	f, err := warehouse.Load("../../examples/kilnbrae.json")
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func cask(t *testing.T, f warehouse.File, id string) warehouse.Cask {
	t.Helper()
	for _, c := range f.Casks {
		if c.ID == id {
			return c
		}
	}
	t.Fatalf("no %s", id)
	return warehouse.Cask{}
}

func TestFromAGauge(t *testing.T) {
	f := load(t)
	e, err := stock.Of(f, cask(t, f, "KB-0412"), on)
	if err != nil {
		t.Fatal(err)
	}
	if e.Base != "2019-11-21" || e.Volume >= 409 || e.Volume < 360 || e.Strength >= 0.601 {
		t.Fatalf("five more years from the 2019 gauge: %+v", e)
	}
	if math.Abs(e.Alcohol()-e.Volume*e.Strength) > 1e-9 || e.Age() < 15*365 {
		t.Fatal("alcohol and age")
	}
	if e.Since != 1927 {
		t.Fatalf("since %v", e.Since)
	}
}

func TestFromTheFill(t *testing.T) {
	f := load(t)
	c := cask(t, f, "KB-1544")
	e, err := stock.Of(f, c, on)
	if err != nil {
		t.Fatal(err)
	}
	if e.Base != "fill" || e.Volume >= c.Volume || !e.BaseDate.Equal(c.Filled) {
		t.Fatalf("got %+v", e)
	}
}

func TestAGaugeWithNoStrength(t *testing.T) {
	f, err := warehouse.Parse(strings.NewReader(`{"name": "x", "casks": [{"id": "a", "type": "barrel",
	  "filled": "2015-01-01", "strength": "63.5%", "gauges": [{"date": "2020-01-01", "volume": "185 l"}]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	e, err := stock.Of(f, f.Casks[0], on)
	if err != nil {
		t.Fatal(err)
	}
	if e.Strength >= 0.635 || e.Strength < 0.55 || e.Volume >= 185 {
		t.Fatalf("got %+v", e)
	}
}

func TestNotYetFilled(t *testing.T) {
	f := load(t)
	if _, err := stock.Of(f, cask(t, f, "KB-2001"), time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)); err == nil {
		t.Fatal("estimate before the fill")
	}
}

func TestAllAndSum(t *testing.T) {
	f := load(t)
	es, err := stock.All(f, on)
	if err != nil {
		t.Fatal(err)
	}
	if len(es) != 14 {
		t.Fatalf("got %d", len(es))
	}
	tot := stock.Sum(es)
	if tot.Casks != 14 || tot.Volume <= 0 || tot.Volume >= 3630 || tot.Alcohol >= tot.Volume {
		t.Fatalf("totals %+v", tot)
	}
	early, _ := stock.All(f, time.Date(2016, 1, 1, 0, 0, 0, 0, time.UTC))
	if len(early) != 7 {
		t.Fatalf("seven casks filled by 2016, got %d", len(early))
	}
}
