package cli

import (
	"encoding/csv"
	"fmt"
	"sort"
	"strings"

	"github.com/craftbyte-dev/crozeworks/strength"
	"github.com/craftbyte-dev/crozeworks/units"
	"github.com/craftbyte-dev/crozeworks/warehouse"
)

func init() {
	register("list", command{
		summary: "the casks in a warehouse, picked by size, floor, spirit, previous contents or age",
		usage: "crozeworks list [--size S] [--floor F] [--spirit S] [--seasons P] [--older-than A] " +
			"[--younger-than A] [--sort id|age|strength|place] [--on DATE] [--csv | --json] WAREHOUSE.json",
		run: runList,
	})
	examples["list"] = "crozeworks list --seasons sherry --on 2025-03-01 examples/kilnbrae.json"
}

// casksFilter picks casks.
type casksFilter struct {
	size, spirit, seasons string
	floor                 int
	older, younger        float64 // days, 0 for no bound
}

func (cf casksFilter) keep(c warehouse.Cask, age float64) bool {
	switch {
	case cf.size != "" && !strings.EqualFold(c.Type.Name, cf.size):
		return false
	case cf.spirit != "" && !strings.EqualFold(c.Spirit, cf.spirit):
		return false
	case cf.seasons != "" && !strings.EqualFold(c.Seasons, cf.seasons):
		return false
	case cf.floor >= 0 && (!c.At.Placed() || c.At.Floor != cf.floor):
		return false
	case cf.older > 0 && age < cf.older:
		return false
	case cf.younger > 0 && age >= cf.younger:
		return false
	}
	return true
}

func runList(e env, args []string) error {
	fs := flags("list")
	override := unitsFlag(fs)
	onText := onFlag(fs)
	size := fs.String("size", "", "only casks of this size")
	floor := fs.Int("floor", -1, "only casks on this floor")
	spirit := fs.String("spirit", "", "only casks of this spirit")
	seasons := fs.String("seasons", "", "only casks that held this before")
	olderText := fs.String("older-than", "", "only casks at least this old, such as 10 years")
	youngerText := fs.String("younger-than", "", "only casks younger than this")
	sortBy := fs.String("sort", "id", "order by id, age, strength or place")
	asCSV := fs.Bool("csv", false, "write the list as CSV")
	asJSON := fs.Bool("json", false, "write the list as JSON")
	path, err := oneFile(fs, args)
	if err != nil {
		return err
	}
	on, err := onDate(*onText)
	if err != nil {
		return err
	}
	if *asCSV && *asJSON {
		return usagef("give --csv or --json, not both")
	}
	cf := casksFilter{size: *size, spirit: *spirit, seasons: *seasons, floor: *floor}
	for _, b := range []struct {
		text string
		into *float64
		name string
	}{{*olderText, &cf.older, "--older-than"}, {*youngerText, &cf.younger, "--younger-than"}} {
		if b.text == "" {
			continue
		}
		if *b.into, err = units.Positive(b.text, units.Duration); err != nil {
			return usagef("%s: %v", b.name, err)
		}
	}
	f, sys, err := loadWarehouse(path, *override)
	if err != nil {
		return err
	}
	var picked []warehouse.Cask
	for _, c := range f.Casks {
		if cf.keep(c, c.Age(on)) {
			picked = append(picked, c)
		}
	}
	less := map[string]func(a, b warehouse.Cask) bool{
		"id":       func(a, b warehouse.Cask) bool { return a.ID < b.ID },
		"age":      func(a, b warehouse.Cask) bool { return a.Filled.Before(b.Filled) },
		"strength": func(a, b warehouse.Cask) bool { return a.Strength > b.Strength },
		"place": func(a, b warehouse.Cask) bool {
			pa, pb := a.At, b.At
			if pa.Placed() != pb.Placed() {
				return pa.Placed()
			}
			if pa.Floor != pb.Floor {
				return pa.Floor < pb.Floor
			}
			if pa.Rick != pb.Rick {
				return pa.Rick < pb.Rick
			}
			if pa.Tier != pb.Tier {
				return pa.Tier < pb.Tier
			}
			return pa.Position < pb.Position
		},
	}[*sortBy]
	if less == nil {
		return usagef("--sort: order by id, age, strength or place, not %q", *sortBy)
	}
	sort.SliceStable(picked, func(i, j int) bool { return less(picked[i], picked[j]) })
	type row struct {
		ID       string  `json:"id"`
		Size     string  `json:"size"`
		Filled   string  `json:"filled"`
		AgeDays  float64 `json:"age_days"`
		Strength float64 `json:"strength"`
		Volume   float64 `json:"volume_l"`
		Seasons  string  `json:"seasons"`
		Place    string  `json:"place"`
	}
	rows := make([]row, len(picked))
	for i, c := range picked {
		rows[i] = row{ID: c.ID, Size: c.Type.Name, Filled: c.Filled.Format(warehouse.DateLayout),
			AgeDays: round(c.Age(on), 0), Strength: round(c.Strength, 4), Volume: round(c.Volume, 1),
			Seasons: c.Seasons, Place: c.At.String()}
	}
	switch {
	case *asJSON:
		return writeJSON(e, rows)
	case *asCSV:
		w := csv.NewWriter(e.stdout)
		_ = w.Write([]string{"id", "size", "filled", "age_days", "strength", "volume_" + sys.Volume, "seasons", "place"})
		for i, r := range rows {
			_ = w.Write([]string{r.ID, r.Size, r.Filled, fmt.Sprint(r.AgeDays), strength.Percent(r.Strength),
				units.Number(units.In(picked[i].Volume, units.Volume, sys.Volume), sys.VolumeDecimals), r.Seasons, r.Place})
		}
		w.Flush()
		return w.Error()
	}
	if len(picked) == 0 {
		fmt.Fprintln(e.stdout, "no casks match")
		return nil
	}
	t := newTable(e.stdout, "cask", "size", "filled", "age", "at", "volume", "held", "place")
	for _, c := range picked {
		t.row(c.ID, c.Type.Name, c.Filled.Format(warehouse.DateLayout), units.Age(c.Age(on)),
			strength.Percent(c.Strength), sys.Write(c.Volume, units.Volume), c.Seasons, c.At.String())
	}
	t.flush()
	fmt.Fprintf(e.stdout, "\n%d of %d casks\n", len(picked), len(f.Casks))
	return nil
}
