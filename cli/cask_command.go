package cli

import (
	"fmt"
	"math"
	"strings"

	"github.com/craftbyte-dev/crozeworks/mature"
	"github.com/craftbyte-dev/crozeworks/regauge"
	"github.com/craftbyte-dev/crozeworks/stock"
	"github.com/craftbyte-dev/crozeworks/strength"
	"github.com/craftbyte-dev/crozeworks/units"
	"github.com/craftbyte-dev/crozeworks/warehouse"
)

func init() {
	register("cask", command{
		summary: "everything about one cask: its fill, gauges, estimated contents, leak check and what the oak has given",
		usage:   "crozeworks cask ID [--on DATE] [--json] WAREHOUSE.json",
		run:     runCask,
	})
	examples["cask"] = "crozeworks cask KB-0688 --on 2025-03-01 examples/kilnbrae.json"
}

func runCask(e env, args []string) error {
	fs := flags("cask")
	override := unitsFlag(fs)
	onText := onFlag(fs)
	asJSON := fs.Bool("json", false, "write the cask as JSON")
	words, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if len(words) != 2 {
		return usagef("give a cask's id and the warehouse file")
	}
	id, path := words[0], words[1]
	if strings.HasSuffix(id, ".json") {
		id, path = path, id
	}
	on, err := onDate(*onText)
	if err != nil {
		return err
	}
	f, sys, err := loadWarehouse(path, *override)
	if err != nil {
		return err
	}
	var c warehouse.Cask
	found := false
	for _, k := range f.Casks {
		if strings.EqualFold(k.ID, id) {
			c, found = k, true
		}
	}
	if !found {
		return fmt.Errorf("no cask %q in %s", id, f.Name)
	}
	est, err := stock.Of(f, c, on)
	if err != nil {
		return err
	}
	spans, err := regauge.Spans(f, c, on, c.Type.Stave)
	if err != nil {
		return err
	}
	verdict, _ := regauge.DefaultLimits.JudgeCask(spans)
	w := mature.Wood{Species: c.Oak, Finish: c.Finish, Fill: c.Fill, Seasons: c.Seasons, Ratio: c.Type.SurfaceRatio()}
	days := int(math.Round(c.Age(on)))
	drawn, err := mature.Draw(w, f.AirFrom(c, c.Filled), c.Strength, days, math.Max(1, float64(days)))
	if err != nil {
		return err
	}
	got := drawn[len(drawn)-1]
	if *asJSON {
		gauges := make([]map[string]any, 0, len(c.Gauges))
		for _, g := range c.Gauges {
			row := map[string]any{"date": g.Date.Format(warehouse.DateLayout), "volume_l": round(g.Volume, 2)}
			if g.Strength > 0 {
				row["strength"] = round(g.Strength, 4)
			}
			gauges = append(gauges, row)
		}
		return writeJSON(e, map[string]any{
			"id": c.ID, "size": c.Type.Name, "filled": c.Filled.Format(warehouse.DateLayout),
			"fill_strength": round(c.Strength, 4), "fill_l": round(c.Volume, 2), "oak": c.Oak.Name,
			"finish": c.Finish.String(), "fill": c.Fill, "seasons": c.Seasons, "place": c.At.String(),
			"gauges": gauges, "estimate_l": round(est.Volume, 2), "estimate_strength": round(est.Strength, 4),
			"estimate_from": est.Base, "verdict": verdict.String(), "colour": round(got.Colour, 1),
			"tannin": round(got.Tannin, 1), "cleaned": round(got.Cleaned, 3),
		})
	}
	fill := "new"
	if c.Fill > 1 {
		fill = fmt.Sprintf("fill %d, held %s before", c.Fill, c.Seasons)
	}
	fmt.Fprintf(e.stdout, "%s: a %s of %s oak, %s, %s\n", c.ID, c.Type.Name, c.Oak.Name, c.Finish, fill)
	if c.Spirit != "" {
		fmt.Fprintf(e.stdout, "  holds %s, ", c.Spirit)
	} else {
		fmt.Fprint(e.stdout, "  ")
	}
	fmt.Fprintf(e.stdout, "filled %s with %s at %s\n", c.Filled.Format("2 January 2006"), sys.Write(c.Volume, units.Volume),
		strength.Percent(c.Strength))
	fmt.Fprintf(e.stdout, "  lies at %s of a %s store in %s\n", c.At, f.Store.Name, f.Climate.Where)
	for _, g := range c.Gauges {
		if g.Date.After(on) {
			continue
		}
		at := ""
		if g.Strength > 0 {
			at = " at " + strength.Percent(g.Strength)
		}
		fmt.Fprintf(e.stdout, "  gauged %s: %s%s\n", g.Date.Format("2 January 2006"), sys.Write(g.Volume, units.Volume), at)
	}
	fmt.Fprintf(e.stdout, "on %s, %s old, it should hold %s at %s, from its %s\n", on.Format("2 January 2006"),
		units.Age(c.Age(on)), sys.Write(est.Volume, units.Volume), strength.Percent(est.Strength), baseWord(est.Base))
	if len(spans) > 0 {
		fmt.Fprintf(e.stdout, "  its gauges say it is %s\n", verdict)
	} else {
		fmt.Fprintln(e.stdout, "  it has never been gauged")
	}
	fmt.Fprintf(e.stdout, "  the oak has given colour %s, vanilla %s, tannin %s; the new make is %s%% gone\n",
		number(got.Colour, 0), number(got.Vanillin, 0), number(got.Tannin, 0), number(got.Cleaned*100, 0))
	return nil
}

func baseWord(base string) string {
	if base == "fill" {
		return "fill"
	}
	return "gauge of " + base
}
