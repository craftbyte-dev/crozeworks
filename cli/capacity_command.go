package cli

import (
	"fmt"
	"sort"
	"strings"

	"github.com/craftbyte-dev/crozeworks/warehouse"
)

func init() {
	register("capacity", command{
		summary: "how full a warehouse is by its racking, and a free place for each cask without one",
		usage:   "crozeworks capacity --ricks N --places N [--tiers N] [--numbered] [--on DATE] [--json] WAREHOUSE.json",
		run:     runCapacity,
	})
	examples["capacity"] = "crozeworks capacity --ricks 3 --tiers 3 --places 4 --on 2025-03-01 examples/kilnbrae.json"
}

func runCapacity(e env, args []string) error {
	fs := flags("capacity")
	onText := onFlag(fs)
	ricks := fs.Int("ricks", 0, "ricks on each floor")
	tiers := fs.Int("tiers", 0, "tiers in each rick (as high as the store stacks)")
	places := fs.Int("places", 0, "places along each tier")
	numbered := fs.Bool("numbered", false, "ricks are numbered 1, 2, 3 rather than lettered")
	asJSON := fs.Bool("json", false, "write the result as JSON")
	path, err := oneFile(fs, args)
	if err != nil {
		return err
	}
	on, err := onDate(*onText)
	if err != nil {
		return err
	}
	if *ricks == 0 || *places == 0 {
		return usagef("give the --ricks on a floor and the --places along a tier")
	}
	f, _, err := loadWarehouse(path, "")
	if err != nil {
		return err
	}
	l := warehouse.Layout{Ricks: *ricks, Tiers: *tiers, Places: *places, Numbered: *numbered}
	if l.Tiers == 0 {
		l.Tiers = warehouse.MaxTiers[f.Store.Name]
	}
	if err := l.Validate(f); err != nil {
		return usagef("%v", err)
	}
	r, err := warehouse.Measure(f, l, on)
	if err != nil {
		return err
	}
	ids := make([]string, 0, len(r.Suggest))
	for id := range r.Suggest {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	if *asJSON {
		suggest := map[string]string{}
		for _, id := range ids {
			suggest[id] = r.Suggest[id].String()
		}
		if err := writeJSON(e, map[string]any{"capacity": r.Capacity, "used": r.Used, "free": r.Free(),
			"by_floor": r.ByFloor, "outside": r.Outside, "suggest": suggest, "no_room": r.Unplaced}); err != nil {
			return err
		}
	} else {
		fmt.Fprintf(e.stdout, "%s holds %d casks in %d places: %d free, %s%% full\n", f.Name, r.Used, r.Capacity, r.Free(),
			number(float64(r.Used)/float64(r.Capacity)*100, 0))
		perFloor := l.Ricks * l.Tiers * l.Places
		t := newTable(e.stdout, "floor", "casks", "free")
		for fl, n := range r.ByFloor {
			t.row(fmt.Sprint(fl), fmt.Sprint(n), fmt.Sprint(perFloor-n))
		}
		t.flush()
		for _, id := range ids {
			fmt.Fprintf(e.stdout, "put %s at %s\n", id, r.Suggest[id])
		}
		if len(r.Outside) > 0 {
			fmt.Fprintf(e.stdout, "placed outside the racking: %s\n", strings.Join(r.Outside, ", "))
		}
		if r.Unplaced > 0 {
			fmt.Fprintf(e.stdout, "%d casks have no place and there is no room for them\n", r.Unplaced)
		}
	}
	if len(r.Outside) > 0 || r.Unplaced > 0 {
		return errFindings
	}
	return nil
}
