package cli

import (
	"fmt"
	"math"
	"sort"

	"github.com/craftbyte-dev/crozeworks/strength"
	"github.com/craftbyte-dev/crozeworks/units"
)

func init() {
	register("info", command{
		summary: "what a warehouse holds: its casks by size, floor and age, and the spirit filled",
		usage:   "crozeworks info [--on DATE] [--units si|us|imperial] [--json] WAREHOUSE.json",
		run:     runInfo,
	})
	examples["info"] = "crozeworks info --on 2025-03-01 examples/kilnbrae.json"
}

func runInfo(e env, args []string) error {
	fs := flags("info")
	override := unitsFlag(fs)
	onText := onFlag(fs)
	asJSON := fs.Bool("json", false, "write the summary as JSON, in litres")
	path, err := oneFile(fs, args)
	if err != nil {
		return err
	}
	on, err := onDate(*onText)
	if err != nil {
		return err
	}
	f, sys, err := loadWarehouse(path, *override)
	if err != nil {
		return err
	}
	bySize := map[string]int{}
	byFloor := map[int]int{}
	filled, alcohol := 0.0, 0.0
	youngest, oldest := math.Inf(1), math.Inf(-1)
	unplaced := 0
	for _, c := range f.Casks {
		bySize[c.Type.Name]++
		if c.At.Placed() {
			byFloor[c.At.Floor]++
		} else {
			unplaced++
		}
		filled += c.Volume
		alcohol += strength.Alcohol(c.Volume, c.Strength)
		age := c.Age(on)
		youngest, oldest = math.Min(youngest, age), math.Max(oldest, age)
	}
	sizes := make([]string, 0, len(bySize))
	for s := range bySize {
		sizes = append(sizes, s)
	}
	sort.Strings(sizes)
	if *asJSON {
		doc := map[string]any{"name": f.Name, "climate": f.Climate.Name, "store": f.Store.Name, "floors": f.Floors,
			"casks": len(f.Casks), "by_size": bySize, "filled_l": round(filled, 1), "filled_lpa": round(alcohol, 1),
			"unplaced": unplaced}
		if len(f.Casks) > 0 {
			doc["youngest_days"] = round(youngest, 0)
			doc["oldest_days"] = round(oldest, 0)
		}
		return writeJSON(e, doc)
	}
	fmt.Fprintf(e.stdout, "%s: a %s store of %d floors in %s\n", f.Name, f.Store.Name, f.Floors, f.Climate.Where)
	if len(f.Casks) == 0 {
		fmt.Fprintln(e.stdout, "  no casks")
		return nil
	}
	fmt.Fprintf(e.stdout, "  %d casks, filled with %s holding %s litres of pure alcohol\n", len(f.Casks),
		sys.Write(filled, units.Volume), number(alcohol, 1))
	fmt.Fprintf(e.stdout, "  on %s the youngest is %s old and the oldest %s\n", on.Format("2 January 2006"),
		units.Age(youngest), units.Age(oldest))
	if youngest < 0 {
		fmt.Fprintln(e.stdout, "  some casks are filled after that date")
	}
	fmt.Fprintln(e.stdout)
	t := newTable(e.stdout, "size", "casks")
	for _, s := range sizes {
		t.row(s, fmt.Sprint(bySize[s]))
	}
	t.flush()
	fmt.Fprintln(e.stdout)
	t = newTable(e.stdout, "floor", "casks")
	for fl := 0; fl < f.Floors; fl++ {
		t.row(fmt.Sprint(fl), fmt.Sprint(byFloor[fl]))
	}
	if unplaced > 0 {
		t.row("no place", fmt.Sprint(unplaced))
	}
	t.flush()
	return nil
}
