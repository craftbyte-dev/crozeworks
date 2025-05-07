package warehouse_test

import (
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/crozeworks/warehouse"
)

func TestEventsOfACask(t *testing.T) {
	f := parse(t, moved)
	ev := f.Casks[0].Events()
	if len(ev) != 3 || ev[0].Kind != "filled" || ev[1].Kind != "moved" || ev[2].Kind != "moved" {
		t.Fatalf("got %+v", ev)
	}
	if !strings.Contains(ev[1].What, "from floor 6 rick 1 tier 1 place 1 to floor 3 rick 4") {
		t.Fatalf("first move %q", ev[1].What)
	}
	if !strings.Contains(ev[2].What, "to floor 0 rick 9") {
		t.Fatalf("last move %q", ev[2].What)
	}
	if !strings.Contains(ev[0].What, "into a new barrel") {
		t.Fatalf("fill %q", ev[0].What)
	}
}

func TestHistoryOfTheExample(t *testing.T) {
	f, err := warehouse.Load("../../examples/kilnbrae.json")
	if err != nil {
		t.Fatal(err)
	}
	all := f.History(time.Time{}, time.Time{})
	for i := 1; i < len(all); i++ {
		if all[i].Date.Before(all[i-1].Date) {
			t.Fatal("not in date order")
		}
	}
	gauged := f.History(time.Time{}, time.Time{}, "Gauged")
	for _, e := range gauged {
		if e.Kind != "gauged" {
			t.Fatalf("kept a %s", e.Kind)
		}
	}
	if len(gauged) != 6 {
		t.Fatalf("%d gauges", len(gauged))
	}
	span := f.History(day("2019-01-01"), day("2020-12-31"))
	for _, e := range span {
		if e.Date.Year() < 2019 || e.Date.Year() > 2020 {
			t.Fatalf("%v is outside the dates", e.Date)
		}
	}
	if len(span) == 0 {
		t.Fatal("something happened in 2019 and 2020")
	}
	refill := f.Casks[0].Events()[0].What
	if !strings.Contains(refill, "butt on its fill 2, ex sherry") {
		t.Fatalf("got %q", refill)
	}
}
