package warehouse_test

import (
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/crozeworks/warehouse"
)

const moved = `{"name": "Tall", "store": "rickhouse", "climate": "kentucky", "casks": [
  {"id": "a", "type": "barrel", "filled": "2019-04-15", "strength": "62.5%",
   "at": {"floor": 0, "rick": "9", "tier": 1, "position": 1},
   "moves": [{"date": "2021-04-15", "from": {"floor": 6, "rick": "1", "tier": 1, "position": 1}},
             {"date": "2023-04-15", "from": {"floor": 3, "rick": "4", "tier": 1, "position": 2}}]},
  {"id": "b", "type": "barrel", "filled": "2019-04-15", "strength": "62.5%",
   "at": {"floor": 6, "rick": "1", "tier": 1, "position": 2}}]}`

func day(s string) time.Time {
	t, _ := time.Parse(warehouse.DateLayout, s)
	return t
}

func TestPlaceOnFollowsTheMoves(t *testing.T) {
	f := parse(t, moved)
	c := f.Casks[0]
	cases := map[string]int{"2020-01-01": 6, "2021-04-14": 6, "2021-04-15": 3, "2022-06-01": 3, "2023-04-15": 0, "2025-01-01": 0}
	for d, want := range cases {
		if got := c.PlaceOn(day(d)).Floor; got != want {
			t.Fatalf("on %s on floor %d, want %d", d, got, want)
		}
	}
	if f.Casks[1].PlaceOn(day("2020-01-01")) != f.Casks[1].At {
		t.Fatal("an unmoved cask lies where it is")
	}
}

func TestAirFollowsTheMoves(t *testing.T) {
	f := parse(t, moved)
	a, b := f.Casks[0], f.Casks[1]
	summer := 120.0 // days from the fill in April: mid August
	if f.AirFrom(a, a.Filled)(summer) != f.AirFrom(b, b.Filled)(summer) {
		t.Fatal("both lay on the top floor in their first summer")
	}
	late := day("2024-08-15")
	if f.AirFrom(a, late)(0).Temp >= f.AirFrom(b, late)(0).Temp {
		t.Fatal("by 2024 the moved cask lies on the cool ground floor")
	}
	// an unmoved cask's air is the place's own
	if f.AirFrom(b, b.Filled)(400) != f.Place(b).Air()(400) {
		t.Fatal("air differs for an unmoved cask")
	}
}

func TestMoveMistakes(t *testing.T) {
	cask := func(at, moves string) string {
		return `{"name": "x", "floors": 3, "casks": [{"id": "a", "type": "barrel", "filled": "2019-04-15",
		  "strength": "62.5%"` + at + `, "moves": ` + moves + `}]}`
	}
	here := `, "at": {"floor": 0, "rick": "A", "tier": 1, "position": 1}`
	from := `{"floor": 1, "rick": "B", "tier": 1, "position": 1}`
	cases := map[string]string{
		cask(here, `[{"date": "2018-01-01", "from": `+from+`}]`):                                            "before the cask was filled",
		cask(here, `[{"date": "x", "from": `+from+`}]`):                                                     "not a date",
		cask(here, `[{"date": "2020-01-01"}]`):                                                              "needs the place it was moved from",
		cask(here, `[{"date": "2020-01-01", "from": {"floor": 1, "tier": 1, "position": 1}}]`):              "needs a rick",
		cask(here, `[{"date": "2020-01-01", "from": `+from+`}, {"date": "2020-01-01", "from": `+from+`}]`):  "move 2 on 2020-01-01 is not after",
		cask("", `[{"date": "2020-01-01", "from": `+from+`}]`):                                              "needs the place it lies now",
		cask(here, `[{"date": "2020-01-01", "from": {"floor": 5, "rick": "B", "tier": 1, "position": 1}}]`): "moved from floor 5",
	}
	for text, want := range cases {
		_, err := warehouse.Parse(strings.NewReader(text))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%s\nwant %q, got %v", text, want, err)
		}
	}
}
