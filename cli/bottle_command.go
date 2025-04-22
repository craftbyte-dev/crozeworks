package cli

import (
	"fmt"
	"time"

	"github.com/craftbyte-dev/crozeworks/stock"
	"github.com/craftbyte-dev/crozeworks/strength"
	"github.com/craftbyte-dev/crozeworks/units"
	"github.com/craftbyte-dev/crozeworks/warehouse"
)

func init() {
	register("bottle", command{
		summary: "when each cask comes of age, what it will hold then and how many bottles it fills",
		usage: "crozeworks bottle [--age A] [--to S] [--bottle B] [--on DATE] [--until DATE] [--by-year] " +
			"[--json] WAREHOUSE.json",
		run: runBottle,
	})
	examples["bottle"] = "crozeworks bottle --age 12y --to 46% --until 2030-12-31 --on 2025-03-01 examples/kilnbrae.json"
}

func runBottle(e env, args []string) error {
	fs := flags("bottle")
	override := unitsFlag(fs)
	onText := onFlag(fs)
	ageText := fs.String("age", "10 years", "the age a cask is bottled at")
	toText := fs.String("to", "46%", "the bottling strength")
	bottleText := fs.String("bottle", "70 cl", "the bottle size")
	untilText := fs.String("until", "", "only casks coming of age by this date")
	byYear := fs.Bool("by-year", false, "sum the plan by year")
	asJSON := fs.Bool("json", false, "write the plan as JSON")
	path, err := oneFile(fs, args)
	if err != nil {
		return err
	}
	on, err := onDate(*onText)
	if err != nil {
		return err
	}
	var b stock.Bottling
	if b.Age, err = units.Parse(*ageText, units.Duration); err != nil || b.Age < 0 {
		return usagef("--age: give an age such as 12 years")
	}
	if b.Strength, err = strength.Parse(*toText); err != nil {
		return usagef("--to: %v", err)
	}
	if b.Bottle, err = units.Positive(*bottleText, units.Volume); err != nil {
		return usagef("--bottle: %v", err)
	}
	until := time.Time{}
	if *untilText != "" {
		if until, err = time.Parse(warehouse.DateLayout, *untilText); err != nil {
			return usagef("--until: %q is not a date written 2030-12-31", *untilText)
		}
	}
	f, sys, err := loadWarehouse(path, *override)
	if err != nil {
		return err
	}
	all, err := stock.Plan(f, on, b)
	if err != nil {
		return err
	}
	var plan []stock.Ready
	for _, r := range all {
		if until.IsZero() || !r.On.After(until) {
			plan = append(plan, r)
		}
	}
	if *asJSON {
		rows := make([]map[string]any, len(plan))
		for i, r := range plan {
			rows[i] = map[string]any{"id": r.Cask.ID, "ready": r.On.Format(warehouse.DateLayout),
				"volume_l": round(r.Volume, 1), "strength": round(r.Strength, 4), "water_l": round(r.Water, 1),
				"bottles": r.Bottles}
		}
		return writeJSON(e, map[string]any{"age_days": round(b.Age, 0), "strength": b.Strength,
			"bottle_l": b.Bottle, "casks": rows})
	}
	fmt.Fprintf(e.stdout, "%s bottled at %s in %s bottles\n", b.Years(), strength.Percent(b.Strength),
		sys.Show(b.Bottle, units.Volume, 2))
	if len(plan) == 0 {
		fmt.Fprintln(e.stdout, "  no cask comes of age in that time")
		return nil
	}
	if *byYear {
		t := newTable(e.stdout, "year", "casks", "bottles", "alcohol")
		for _, y := range stock.ByYear(plan) {
			t.row(fmt.Sprint(y.Year), fmt.Sprint(y.Casks), fmt.Sprint(y.Bottles), number(y.Alcohol, 1)+" lpa")
		}
		t.flush()
		return nil
	}
	t := newTable(e.stdout, "cask", "ready", "holds", "at", "add water", "bottles")
	bottles := 0
	for _, r := range plan {
		t.row(r.Cask.ID, r.On.Format(warehouse.DateLayout), sys.Write(r.Volume, units.Volume),
			strength.Percent(r.Strength), sys.Write(r.Water, units.Volume), fmt.Sprint(r.Bottles))
		bottles += r.Bottles
	}
	t.flush()
	fmt.Fprintf(e.stdout, "\n%d casks, %d bottles\n", len(plan), bottles)
	return nil
}
