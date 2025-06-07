package warehouse_test

import (
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/crozeworks/warehouse"
)

var march = time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)

func TestMeasureTheExample(t *testing.T) {
	f, err := warehouse.Load("../../examples/kilnbrae.json")
	if err != nil {
		t.Fatal(err)
	}
	r, err := warehouse.Measure(f, warehouse.Layout{Ricks: 3, Tiers: 3, Places: 4}, march)
	if err != nil {
		t.Fatal(err)
	}
	if r.Capacity != 3*3*3*4 || r.Used != 13 || r.Free() != 108-13 {
		t.Fatalf("got %+v", r)
	}
	if r.ByFloor[0] != 5 || r.ByFloor[1] != 4 || r.ByFloor[2] != 4 {
		t.Fatalf("by floor %v", r.ByFloor)
	}
	p, ok := r.Suggest["KB-1904"]
	if !ok || p.Floor != 0 || p.Tier != 1 {
		t.Fatalf("the unplaced grain cask goes low: %v %v", p, ok)
	}
	for _, c := range f.Casks {
		if c.At == p {
			t.Fatalf("suggested %v, where %s already lies", p, c.ID)
		}
	}
}

func TestMeasureOutsideAndFull(t *testing.T) {
	f := parse(t, `{"name": "Tiny", "floors": 1, "casks": [
	  {"id": "a", "type": "barrel", "filled": "2020-01-01", "strength": "63.5%", "at": {"floor": 0, "rick": "A", "tier": 1, "position": 1}},
	  {"id": "b", "type": "barrel", "filled": "2020-01-01", "strength": "63.5%", "at": {"floor": 0, "rick": "Z", "tier": 1, "position": 1}},
	  {"id": "c", "type": "barrel", "filled": "2020-01-01", "strength": "63.5%"},
	  {"id": "d", "type": "barrel", "filled": "2020-01-02", "strength": "63.5%"},
	  {"id": "e", "type": "barrel", "filled": "2030-01-02", "strength": "63.5%"}]}`)
	r, err := warehouse.Measure(f, warehouse.Layout{Ricks: 1, Tiers: 1, Places: 2}, march)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Outside) != 1 || r.Outside[0] != "b" || r.Used != 1 {
		t.Fatalf("got %+v", r)
	}
	if r.Suggest["c"] != (warehouse.Position{Floor: 0, Rick: "A", Tier: 1, Position: 2}) || r.Unplaced != 1 {
		t.Fatalf("the earlier fill takes the last place: %+v", r)
	}
}

func TestRickNames(t *testing.T) {
	f := parse(t, `{"name": "Big", "floors": 1, "store": "racked", "casks": [
	  {"id": "x", "type": "barrel", "filled": "2020-01-01", "strength": "63.5%"}]}`)
	r, _ := warehouse.Measure(f, warehouse.Layout{Ricks: 30, Tiers: 1, Places: 1}, march)
	if r.Suggest["x"].Rick != "A" {
		t.Fatal("first rick")
	}
	full := parse(t, `{"name": "Big", "floors": 1, "store": "racked", "casks": [{"id": "y", "type": "barrel",
	  "filled": "2020-01-01", "strength": "63.5%", "at": {"floor": 0, "rick": "AA", "tier": 1, "position": 1}}]}`)
	r, _ = warehouse.Measure(full, warehouse.Layout{Ricks: 30, Tiers: 1, Places: 1}, march)
	if r.Used != 1 || len(r.Outside) != 0 {
		t.Fatalf("rick AA is the twenty seventh: %+v", r)
	}
	n, _ := warehouse.Measure(full, warehouse.Layout{Ricks: 2, Tiers: 1, Places: 1, Numbered: true}, march)
	if len(n.Outside) != 1 {
		t.Fatal("numbered ricks have no AA")
	}
}

func TestLayoutValidate(t *testing.T) {
	f := parse(t, `{"name": "x", "store": "dunnage"}`)
	cases := []struct {
		l    warehouse.Layout
		want string
	}{
		{warehouse.Layout{Ricks: 0, Tiers: 1, Places: 1}, "ricks"},
		{warehouse.Layout{Ricks: 1, Tiers: 1, Places: 0}, "places"},
		{warehouse.Layout{Ricks: 1, Tiers: 0, Places: 1}, "tier"},
		{warehouse.Layout{Ricks: 1, Tiers: 5, Places: 1}, "stacks 3 high"},
	}
	for _, c := range cases {
		if _, err := warehouse.Measure(f, c.l, march); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%+v: got %v", c.l, err)
		}
	}
}
