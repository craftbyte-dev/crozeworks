package cli

import (
	"fmt"

	"github.com/craftbyte-dev/crozeworks/label"
	"github.com/craftbyte-dev/crozeworks/strength"
	"github.com/craftbyte-dev/crozeworks/units"
)

func init() {
	register("label", command{
		summary: "whether a label's strength and a batch's fills meet the rules, exiting 3 when they do not",
		usage: "crozeworks label [--declared S (--measured S | --apparent A --temperature T)] " +
			"[--bottle B --fills LIST] [--spread V] [--json]",
		run: runLabel,
	})
	examples["label"] = `crozeworks label --declared 46% --measured 46.2% --bottle 70cl --fills "701,699,703,700,702 ml"`
}

func runLabel(e env, args []string) error {
	fs := flags("label")
	declText := fs.String("declared", "", "the strength on the label")
	measText := fs.String("measured", "", "the strength measured, at 20 C")
	appText := fs.String("apparent", "", "an alcoholometer reading, with --temperature")
	tempText := fs.String("temperature", "", "the temperature it was read at")
	bottleText := fs.String("bottle", "70 cl", "the volume on the label")
	fillsText := fs.String("fills", "", "the volumes measured in sample bottles, split by commas with a unit")
	spreadText := fs.String("spread", "", "the filler's spread, to give the fill to set it to")
	asJSON := fs.Bool("json", false, "write the verdicts as JSON")
	if err := noFiles(fs, args); err != nil {
		return err
	}
	if *declText == "" && *fillsText == "" {
		return usagef("give a --declared strength to check, or --fills, or both")
	}
	failed := false
	doc := map[string]any{}
	var lines []string
	if *declText != "" {
		declared, err := strength.Parse(*declText)
		if err != nil {
			return usagef("--declared: %v", err)
		}
		measured, _, err := readStrength(*measText, *appText, *tempText)
		if err != nil {
			return err
		}
		if measured == 0 {
			return usagef("--declared needs the --measured strength, or an --apparent reading")
		}
		ok, off := label.Strength(declared, measured)
		failed = failed || !ok
		doc["strength_ok"], doc["strength_off"] = ok, round(off, 4)
		verdict := "within"
		if !ok {
			verdict = "outside"
		}
		lines = append(lines, fmt.Sprintf("strength: %s declared, %s measured, %s points off, %s the 0.3 allowed",
			strength.Percent(declared), strength.Percent(measured), signed(off*100, 2), verdict))
		if !ok {
			lines = append(lines, fmt.Sprintf("  declare %s instead", strength.Percent(label.Declare(measured))))
		}
	}
	bottle, err := units.Positive(*bottleText, units.Volume)
	if err != nil {
		return usagef("--bottle: %v", err)
	}
	if *fillsText != "" {
		fills, err := parseList(*fillsText, units.Volume)
		if err != nil {
			return usagef("--fills: %v", err)
		}
		b, err := label.Fills(bottle, fills)
		if err != nil {
			return err
		}
		failed = failed || !b.Passes()
		doc["fills_ok"], doc["mean_l"], doc["short"], doc["bad"] = b.Passes(), round(b.Mean, 5), b.Short, b.Bad
		verdict := "pass"
		if !b.Passes() {
			verdict = "fail"
		}
		lines = append(lines, fmt.Sprintf("fills: %d bottles of %s hold %s on average; %d short by more than %s, %d by twice it: %s",
			b.Count, units.Format(bottle, units.Volume, "ml", 0), units.Format(b.Mean, units.Volume, "ml", 1), b.Short,
			units.Format(b.TNE, units.Volume, "ml", 1), b.Bad, verdict))
	}
	if *spreadText != "" {
		spread, err := units.Positive(*spreadText, units.Volume)
		if err != nil {
			return usagef("--spread: %v", err)
		}
		target := label.Target(bottle, spread, 2)
		doc["target_l"] = round(target, 5)
		lines = append(lines, fmt.Sprintf("set the filler to %s to stay clear by two spreads",
			units.Format(target, units.Volume, "ml", 1)))
	}
	if *asJSON {
		if err := writeJSON(e, doc); err != nil {
			return err
		}
	} else {
		for _, l := range lines {
			fmt.Fprintln(e.stdout, l)
		}
	}
	if failed {
		return errFindings
	}
	return nil
}
