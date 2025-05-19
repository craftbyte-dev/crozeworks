package cli

import (
	"fmt"

	"github.com/craftbyte-dev/crozeworks/cask"
	"github.com/craftbyte-dev/crozeworks/gauge"
	"github.com/craftbyte-dev/crozeworks/regauge"
	"github.com/craftbyte-dev/crozeworks/strength"
	"github.com/craftbyte-dev/crozeworks/units"
)

func init() {
	register("regauge", command{
		summary: "a cask's contents from its weight and strength, checked against a dip",
		usage: "crozeworks regauge --gross G [--tare T | --cask NAME] (--strength S | --apparent A --temperature T) " +
			"[--wet W] [--json]",
		run: runRegauge,
	})
	examples["regauge"] = "crozeworks regauge --cask hogshead --gross 286kg --apparent 61.2% --temperature 11C --wet 560mm"
}

func runRegauge(e env, args []string) error {
	fs := flags("regauge")
	override := unitsFlag(fs)
	grossText := fs.String("gross", "", "the cask's weight full")
	tareText := fs.String("tare", "", "the cask's weight empty (the standard size's usual if not given)")
	caskName := fs.String("cask", "", "the standard size, for its usual tare and to check a dip")
	strText := fs.String("strength", "", "the true strength at 20 C")
	appText := fs.String("apparent", "", "the alcoholometer reading, with --temperature")
	tempText := fs.String("temperature", "", "the spirit's temperature when read")
	wetText := fs.String("wet", "", "a wet dip taken at the same time, to check against")
	asJSON := fs.Bool("json", false, "write the result as JSON")
	if err := noFiles(fs, args); err != nil {
		return err
	}
	sys, err := system(*override, units.Metric)
	if err != nil {
		return err
	}
	var w regauge.Weighing
	if w.Gross, err = units.Positive(*grossText, units.Mass); err != nil {
		return usagef("--gross: %v", err)
	}
	var entry cask.Entry
	if *caskName != "" {
		if entry, err = cask.Named(*caskName); err != nil {
			return usagef("--cask: %v", err)
		}
		w.Tare = entry.Tare
	}
	if *tareText != "" {
		if w.Tare, err = units.Positive(*tareText, units.Mass); err != nil {
			return usagef("--tare: %v", err)
		}
	}
	if w.Tare == 0 {
		return usagef("give the --tare, or the --cask for its usual tare")
	}
	abv, _, err := readStrength(*strText, *appText, *tempText)
	if err != nil {
		return err
	}
	if abv == 0 {
		return usagef("give the --strength, or an --apparent reading and its --temperature")
	}
	w.Strength = abv
	r, err := regauge.Weigh(w)
	if err != nil {
		return err
	}
	var dipped float64
	if *wetText != "" {
		if *caskName == "" {
			return usagef("--wet needs the --cask it was taken in")
		}
		wet, err := units.Parse(*wetText, units.Length)
		if err != nil {
			return usagef("--wet: %v", err)
		}
		if dipped, err = gauge.Lying(entry.Cask, wet); err != nil {
			return err
		}
	}
	if *asJSON {
		doc := map[string]any{"net_kg": round(r.Net, 2), "litres": round(r.Litres, 2),
			"alcohol_lpa": round(r.Alcohol, 2), "density_kg_m3": round(r.Density, 2), "strength": round(abv, 4)}
		if *wetText != "" {
			doc["dipped_l"] = round(dipped, 2)
			doc["dip_less_weight_l"] = round(dipped-r.Litres, 2)
		}
		return writeJSON(e, doc)
	}
	fmt.Fprintf(e.stdout, "%s gross less %s tare is %s of spirit at %s\n", sys.Show(w.Gross, units.Mass, 1),
		sys.Show(w.Tare, units.Mass, 1), sys.Show(r.Net, units.Mass, 1), strength.Percent(abv))
	fmt.Fprintf(e.stdout, "  at %s that is %s at 20 C, %s litres of pure alcohol\n", sys.Show(r.Density, units.Density, 2),
		sys.Write(r.Litres, units.Volume), number(r.Alcohol, 2))
	if *wetText != "" {
		diff := dipped - r.Litres
		fmt.Fprintf(e.stdout, "  the dip gives %s, %s from the weight\n", sys.Write(dipped, units.Volume),
			signed(units.In(diff, units.Volume, sys.Volume), sys.VolumeDecimals)+" "+sys.Volume)
		if diff < -2 {
			fmt.Fprintln(e.stdout, "  a dip this far short is often spirit soaked into the oak, weighed as contents against a dry tare")
		}
		if diff > 2 {
			fmt.Fprintln(e.stdout, "  a dip this far over suggests a dented stave, a cask off level, or a tare chalked too heavy")
		}
	}
	return nil
}
