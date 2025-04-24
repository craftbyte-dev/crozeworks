package cli

import (
	"fmt"
	"sort"

	"github.com/craftbyte-dev/crozeworks/rotate"
	"github.com/craftbyte-dev/crozeworks/units"
)

func init() {
	register("rotate", command{
		summary: "casks to swap between floors so each year's fill matures alike",
		usage:   "crozeworks rotate [--gap Y] [--doses] [--on DATE] [--json] WAREHOUSE.json",
		run:     runRotate,
	})
	examples["rotate"] = "crozeworks rotate --gap 0.5 --on 2025-03-01 examples/hollow-fork.json"
}

func runRotate(e env, args []string) error {
	fs := flags("rotate")
	onText := onFlag(fs)
	gap := fs.Float64("gap", 1, "swap casks whose maturing differs by at least this many years at 15 C")
	doses := fs.Bool("doses", false, "list every cask's maturing so far instead of the swaps")
	asJSON := fs.Bool("json", false, "write the swaps as JSON")
	path, err := oneFile(fs, args)
	if err != nil {
		return err
	}
	on, err := onDate(*onText)
	if err != nil {
		return err
	}
	if *gap < 0 {
		return usagef("--gap cannot be negative")
	}
	f, _, err := loadWarehouse(path, "")
	if err != nil {
		return err
	}
	if *doses {
		type row struct {
			id, at   string
			age, dos float64
		}
		var rows []row
		for _, c := range f.Casks {
			if c.Filled.After(on) {
				continue
			}
			rows = append(rows, row{c.ID, c.At.String(), c.Age(on), rotate.Dose(f, c, on)})
		}
		sort.SliceStable(rows, func(i, j int) bool { return rows[i].dos > rows[j].dos })
		t := newTable(e.stdout, "cask", "age", "matured as if at 15 C", "place")
		for _, r := range rows {
			t.row(r.id, units.Age(r.age), units.Age(r.dos*units.Year), r.at)
		}
		t.flush()
		return nil
	}
	swaps, err := rotate.Plan(f, on, *gap)
	if err != nil {
		return err
	}
	if *asJSON {
		rows := make([]map[string]any, len(swaps))
		for i, s := range swaps {
			rows[i] = map[string]any{"batch": s.Batch, "fast": s.Fast.ID, "fast_place": s.Fast.At.String(),
				"slow": s.Slow.ID, "slow_place": s.Slow.At.String(), "gap_years": round(s.Gap(), 2)}
		}
		return writeJSON(e, map[string]any{"warehouse": f.Name, "swaps": rows})
	}
	if len(swaps) == 0 {
		fmt.Fprintf(e.stdout, "every year's fill in %s has matured within %s years at 15 C of itself\n", f.Name, number(*gap, 1))
		return nil
	}
	for _, s := range swaps {
		fmt.Fprintf(e.stdout, "%d fill: swap %s (%s, %s years at 15 C) with %s (%s, %s years)\n", s.Batch,
			s.Fast.ID, s.Fast.At, number(s.FastDose, 1), s.Slow.ID, s.Slow.At, number(s.SlowDose, 1))
	}
	return nil
}
