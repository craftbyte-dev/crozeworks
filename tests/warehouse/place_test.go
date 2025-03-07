package warehouse_test

import (
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/crozeworks/warehouse"
)

const placed = `{
  "name": "Warehouse 7",
  "store": "racked",
  "floors": 4,
  "casks": [
    {"id": "7-1", "type": "barrel", "filled": "2018-04-01", "strength": "63.5%",
     "at": {"floor": 2, "rick": "B", "tier": 3, "position": 14},
     "gauges": [{"date": "2021-04-01", "volume": "185 l", "strength": "62.4%"},
                {"date": "2024-04-01", "wet": "470 mm"}]},
    {"id": "7-2", "type": "barrel", "filled": "2018-04-02", "strength": "63.5%"}
  ]
}`

func TestPositionsAndGauges(t *testing.T) {
	f := parse(t, placed)
	c := f.Casks[0]
	if c.At.String() != "floor 2 rick B tier 3 place 14" || !c.At.Placed() {
		t.Fatalf("got %v", c.At)
	}
	if f.Casks[1].At.Placed() || f.Casks[1].At.String() != "no place" {
		t.Fatal("an unplaced cask")
	}
	if len(c.Gauges) != 2 || c.Gauges[0].Volume != 185 || c.Gauges[0].Strength != 0.624 {
		t.Fatalf("gauges %+v", c.Gauges)
	}
	if v := c.Gauges[1].Volume; v < 150 || v > 185 || c.Gauges[1].Strength != 0 {
		t.Fatalf("a wet dip of 470 mm in a barrel: %+v", c.Gauges[1])
	}
	p := f.Place(c)
	if p.Floor != 2 || p.Start != 90 || p.Store.Name != "racked" {
		t.Fatalf("place %+v", p)
	}
	on, _ := time.Parse(warehouse.DateLayout, "2023-01-01")
	g, ok := c.Latest(on)
	if !ok || g.Volume != 185 {
		t.Fatalf("latest %v %v", g, ok)
	}
	early, _ := time.Parse(warehouse.DateLayout, "2019-01-01")
	if _, ok := c.Latest(early); ok {
		t.Fatal("no gauge yet in 2019")
	}
}

func TestPositionAndGaugeMistakes(t *testing.T) {
	cask := func(extra string) string {
		return `{"name": "x", "floors": 3, "casks": [{"id": "a", "type": "barrel", "filled": "2018-04-01",
		  "strength": "63.5%"` + extra + `}]}`
	}
	cases := map[string]string{
		cask(`, "at": {"floor": 0, "tier": 1, "position": 1}`):                                                     "needs a rick",
		cask(`, "at": {"floor": -1, "rick": "A", "tier": 1, "position": 1}`):                                       "below the ground floor",
		cask(`, "at": {"floor": 0, "rick": "A", "tier": 0, "position": 1}`):                                        "tier 0",
		cask(`, "at": {"floor": 0, "rick": "A", "tier": 1, "position": 0}`):                                        "place 0",
		cask(`, "at": {"floor": 3, "rick": "A", "tier": 1, "position": 1}`):                                        "floor 3 of a warehouse of 3 floors",
		cask(`, "gauges": [{"date": "2019-01-01"}]`):                                                               "gauge 1: needs a volume or a wet dip",
		cask(`, "gauges": [{"date": "1/1/2019", "volume": "190 l"}]`):                                              "not a date",
		cask(`, "gauges": [{"date": "2017-01-01", "volume": "190 l"}]`):                                            "before the cask was filled",
		cask(`, "gauges": [{"date": "2019-01-01", "volume": "190 l", "wet": "1 in"}]`):                             "not both",
		cask(`, "gauges": [{"date": "2019-01-01", "volume": "290 l"}]`):                                            "does not fit",
		cask(`, "gauges": [{"date": "2019-01-01", "volume": "x"}]`):                                                "does not start with a number",
		cask(`, "gauges": [{"date": "2019-01-01", "wet": "9 m"}]`):                                                 "more than the cask",
		cask(`, "gauges": [{"date": "2019-01-01", "wet": "x"}]`):                                                   "does not start with a number",
		cask(`, "gauges": [{"date": "2019-01-01", "volume": "190 l", "strength": "x"}]`):                           "not a strength",
		cask(`, "gauges": [{"date": "2019-01-01", "volume": "190 l"}, {"date": "2019-01-01", "volume": "189 l"}]`): "gauge 2 on 2019-01-01 is not after",
	}
	for text, want := range cases {
		_, err := warehouse.Parse(strings.NewReader(text))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%s\nwant %q, got %v", text, want, err)
		}
	}
	two := `{"name": "x", "casks": [
	  {"id": "a", "type": "barrel", "filled": "2018-04-01", "strength": "63.5%", "at": {"floor": 0, "rick": "A", "tier": 1, "position": 1}},
	  {"id": "b", "type": "barrel", "filled": "2018-04-01", "strength": "63.5%", "at": {"floor": 0, "rick": "A", "tier": 1, "position": 1}}]}`
	if _, err := warehouse.Parse(strings.NewReader(two)); err == nil || !strings.Contains(err.Error(), "a and b are both at") {
		t.Fatalf("got %v", err)
	}
}
