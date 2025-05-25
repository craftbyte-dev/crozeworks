package cli

import (
	"fmt"

	"github.com/craftbyte-dev/crozeworks/blend"
	"github.com/craftbyte-dev/crozeworks/stock"
	"github.com/craftbyte-dev/crozeworks/strength"
	"github.com/craftbyte-dev/crozeworks/units"
)

func init() {
	register("pick", command{
		summary: "the casks to vat for a volume and age, sparing old stock, with the strength in a band",
		usage:   "crozeworks pick --volume V [--age A] [--band LOW,HIGH] [--most N] [--on DATE] [--json] WAREHOUSE.json",
		run:     runPick,
	})
	examples["pick"] = `crozeworks pick --volume 600l --age 10y --band "58%, 61%" --on 2025-03-01 examples/kilnbrae.json`
}

func runPick(e env, args []string) error {
	fs := flags("pick")
	override := unitsFlag(fs)
	onText := onFlag(fs)
	volText := fs.String("volume", "", "the volume the vatting needs")
	ageText := fs.String("age", "0 days", "the youngest a cask may be")
	bandText := fs.String("band", "", "the strengths the vat should fall between, such as 58%, 61%")
	most := fs.Int("most", 0, "the most casks to use")
	asJSON := fs.Bool("json", false, "write the choice as JSON")
	path, err := oneFile(fs, args)
	if err != nil {
		return err
	}
	on, err := onDate(*onText)
	if err != nil {
		return err
	}
	var w blend.Want
	if w.Litres, err = units.Positive(*volText, units.Volume); err != nil {
		return usagef("--volume: %v", err)
	}
	if w.Age, err = units.Parse(*ageText, units.Duration); err != nil || w.Age < 0 {
		return usagef("--age: give an age such as 10 years")
	}
	if *bandText != "" {
		parts := splitTrim(*bandText)
		if len(parts) != 2 {
			return usagef("--band: give a low and a high strength, such as 58%%, 61%%")
		}
		if w.Low, err = strength.Parse(parts[0]); err != nil {
			return usagef("--band: %v", err)
		}
		if w.High, err = strength.Parse(parts[1]); err != nil {
			return usagef("--band: %v", err)
		}
		if w.High < w.Low {
			return usagef("--band: the low strength comes first")
		}
	}
	if *most < 0 {
		return usagef("--most cannot be negative")
	}
	w.Most = *most
	f, sys, err := loadWarehouse(path, *override)
	if err != nil {
		return err
	}
	es, err := stock.All(f, on)
	if err != nil {
		return err
	}
	parts := make([]blend.Part, len(es))
	for i, est := range es {
		parts[i] = blend.Part{Name: est.Cask.ID, Litres: est.Volume, Strength: est.Strength, Age: est.Age()}
	}
	c, err := blend.Pick(parts, w)
	if err != nil {
		return err
	}
	if *asJSON {
		ids := make([]string, len(c.Parts))
		for i, p := range c.Parts {
			ids[i] = p.Name
		}
		doc := map[string]any{"casks": ids, "short": c.Short, "in_band": c.InBand}
		if len(c.Parts) > 0 {
			doc["volume_l"] = round(c.Result.Litres, 1)
			doc["strength"] = round(c.Result.Strength, 4)
			doc["youngest_days"] = round(c.Result.Youngest, 0)
		}
		return writeJSON(e, doc)
	}
	if len(c.Parts) == 0 {
		fmt.Fprintf(e.stdout, "no cask is %s old\n", units.Age(w.Age))
		return nil
	}
	t := newTable(e.stdout, "cask", "holds", "at", "age")
	for _, p := range c.Parts {
		t.row(p.Name, sys.Write(p.Litres, units.Volume), strength.Percent(p.Strength), units.Age(p.Age))
	}
	t.flush()
	fmt.Fprintf(e.stdout, "\n%d casks vat to %s at %s, stating %s\n", len(c.Parts), sys.Write(c.Result.Litres, units.Volume),
		strength.Percent(c.Result.Strength), units.Age(c.Result.Youngest))
	if c.Short {
		fmt.Fprintf(e.stdout, "  short of the %s wanted\n", sys.Write(w.Litres, units.Volume))
	}
	if w.Low > 0 || w.High > 0 {
		if c.InBand {
			fmt.Fprintf(e.stdout, "  within %s to %s\n", strength.Percent(w.Low), strength.Percent(w.High))
		} else {
			fmt.Fprintf(e.stdout, "  no choice of these casks falls within %s to %s\n", strength.Percent(w.Low),
				strength.Percent(w.High))
		}
	}
	return nil
}
