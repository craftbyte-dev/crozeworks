package cli

import (
	"fmt"

	"github.com/craftbyte-dev/crozeworks/mature"
	"github.com/craftbyte-dev/crozeworks/strength"
	"github.com/craftbyte-dev/crozeworks/units"
)

func init() {
	register("rejuvenate", command{
		summary: "what recharring, or shaving, toasting and recharring, would give a tired cask",
		usage: "crozeworks rejuvenate CASK --fill-number N [--seasons P] [--oak O] [--finish F] [--treatment T] " +
			"[--strength S] [--years Y] [--climate C --store S --floor F] [--json]",
		run: runRejuvenate,
	})
	examples["rejuvenate"] = "crozeworks rejuvenate --cask hogshead --fill-number 4 --seasons bourbon --years 8"
}

func runRejuvenate(e env, args []string) error {
	fs := flags("rejuvenate")
	spec := caskFlags(fs)
	where := placeFlags(fs)
	oakOpts := oakFlags(fs)
	override := unitsFlag(fs)
	treatName := fs.String("treatment", "", "rechar, str (shave, toast and rechar) or toast (all of them)")
	strText := fs.String("strength", "63.5%", "the strength the cask will be filled at")
	years := fs.Float64("years", 8, "years to follow the next fill")
	asJSON := fs.Bool("json", false, "write the comparison as JSON")
	if err := noFiles(fs, args); err != nil {
		return err
	}
	sys, err := system(*override, units.Metric)
	if err != nil {
		return err
	}
	c, err := spec.resolve()
	if err != nil {
		return err
	}
	staveT, err := spec.thickness()
	if err != nil {
		return err
	}
	p, err := where.resolve()
	if err != nil {
		return err
	}
	w, err := oakOpts.resolve(c, *spec.name)
	if err != nil {
		return err
	}
	abv, err := strength.Parse(*strText)
	if err != nil {
		return usagef("--strength: %v", err)
	}
	if *years <= 0 || *years > 40 {
		return usagef("--years: follow the next fill for up to 40 years")
	}
	var treatments []mature.Treatment
	if *treatName == "" {
		for _, n := range []string{"toast", "rechar", "str"} {
			t, _ := mature.TreatmentNamed(n)
			treatments = append(treatments, t)
		}
	} else {
		t, err := mature.TreatmentNamed(*treatName)
		if err != nil {
			return usagef("--treatment: %v", err)
		}
		treatments = []mature.Treatment{t}
	}
	days := int(*years*365.25 + 0.5)
	type outcome struct {
		Name     string  `json:"name"`
		Activity float64 `json:"activity"`
		Colour   float64 `json:"colour"`
		Vanilla  float64 `json:"vanilla"`
		Tannin   float64 `json:"tannin"`
		Contents float64 `json:"contents"`
		Cleaned  float64 `json:"cleaned"`
		Gain     float64 `json:"gain_l"`
		Stave    float64 `json:"stave_mm"`
	}
	run := func(name string, wd mature.Wood, shave float64) (outcome, error) {
		x, err := mature.Draw(wd, p.Air(), abv, days, float64(max(days, 1)))
		if err != nil {
			return outcome{}, err
		}
		got := x[len(x)-1]
		bigger := c
		bigger.Bilge += 2 * shave
		bigger.Head += 2 * shave
		return outcome{Name: name, Activity: round(wd.Activity(), 3), Colour: round(got.Colour, 1),
			Vanilla: round(got.Vanillin, 1), Tannin: round(got.Tannin, 1), Contents: round(got.Contents, 1),
			Cleaned: round(got.Cleaned, 3), Gain: round(bigger.Volume()-c.Volume(), 2),
			Stave: round((staveT-shave)*1000, 1)}, nil
	}
	as, err := run("as it is", w, 0)
	if err != nil {
		return err
	}
	outcomes := []outcome{as}
	for _, t := range treatments {
		tw, err := w.Treat(t)
		if err != nil {
			return err
		}
		o, err := run(t.Name, tw, t.Shaves)
		if err != nil {
			return err
		}
		outcomes = append(outcomes, o)
	}
	if *asJSON {
		return writeJSON(e, map[string]any{"cask": c.Name, "fill": w.Fill, "years": *years, "outcomes": outcomes})
	}
	fmt.Fprintf(e.stdout, "%s of %s oak on its fill %d, followed %s at %s in %s\n", c.Name, w.Species.Name, w.Fill,
		units.Age(float64(days)), strength.Percent(abv), p.Year.Where)
	t := newTable(e.stdout, "", "activity", "colour", "vanilla", "tannin", "contents", "cleaned", "holds more", "staves")
	for _, o := range outcomes {
		t.row(o.Name, number(o.Activity*100, 0)+"%", number(o.Colour, 0), number(o.Vanilla, 0), number(o.Tannin, 0),
			number(o.Contents, 0), number(o.Cleaned*100, 0)+"%", sys.Write(o.Gain, units.Volume),
			sys.Show(o.Stave/1000, units.Length, sys.LengthDecimals+1))
	}
	t.flush()
	return nil
}
