package cli

import (
	"fmt"
	"strings"

	"github.com/craftbyte-dev/crozeworks/strength"
	"github.com/craftbyte-dev/crozeworks/units"
)

func init() {
	register("strength", command{
		summary: "a strength on every scale, its density, or a reading corrected to 20 C",
		usage:   "crozeworks strength (STRENGTH | --apparent A --temperature T) [--at T] [--json]",
		run:     runStrength,
	})
	examples["strength"] = "crozeworks strength 11 o.p."
}

func runStrength(e env, args []string) error {
	fs := flags("strength")
	appText := fs.String("apparent", "", "an alcoholometer reading, with --temperature")
	tempText := fs.String("temperature", "", "the temperature the reading was taken at")
	atText := fs.String("at", "", "also give the density at this temperature")
	asJSON := fs.Bool("json", false, "write the result as JSON")
	override := unitsFlag(fs)
	words, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	sys, err := system(*override, units.Metric)
	if err != nil {
		return err
	}
	text := strings.Join(words, " ")
	if text != "" && *appText != "" {
		return usagef("give a strength or --apparent, not both")
	}
	var abv, offset float64
	if text != "" {
		if *tempText != "" {
			return usagef("--temperature goes with --apparent")
		}
		if abv, err = strength.Parse(text); err != nil {
			return usagef("%v", err)
		}
	} else {
		if *appText == "" {
			return usagef("give a strength, such as 63.5%% or 127 proof, or an --apparent reading")
		}
		if abv, offset, err = readStrength("", *appText, *tempText); err != nil {
			return err
		}
	}
	at := strength.Reference
	if *atText != "" {
		if at, err = units.Parse(*atText, units.Temperature); err != nil {
			return usagef("--at: %v", err)
		}
		if err := strength.CheckTemperature(at); err != nil {
			return err
		}
	}
	mix := strength.FromStrength(1, abv)
	density := strength.Density(abv, at)
	if *asJSON {
		doc := map[string]any{"abv": round(abv, 5), "us_proof": round(strength.USProof(abv), 2),
			"uk_proof": round(strength.UKProofDegrees(abv), 2), "by_weight": round(mix.ByWeight(), 5),
			"density_kg_m3": round(density, 2), "density_at_c": round(at, 2)}
		if offset != 0 {
			doc["reading_offset"] = round(offset, 5)
		}
		return writeJSON(e, doc)
	}
	if offset != 0 {
		fmt.Fprintf(e.stdout, "the reading of %s corrects by %s points to %s at 20 C\n",
			strength.Percent(abv+offset), signed(-offset*100, 1), strength.Percent(abv))
	}
	uk, _ := strength.Write(abv, strength.UK)
	us, _ := strength.Write(abv, strength.US)
	fmt.Fprintf(e.stdout, "%s by volume\n", strength.Percent(abv))
	fmt.Fprintf(e.stdout, "  %s, %s\n", us, uk)
	fmt.Fprintf(e.stdout, "  %s in the old British way\n", strength.OverProof(abv))
	fmt.Fprintf(e.stdout, "  %s by weight\n", strength.Percent(mix.ByWeight()))
	fmt.Fprintf(e.stdout, "  density %s at %s\n", sys.Show(density, units.Density, sys.Decimals+1),
		sys.Show(at, units.Temperature, 1))
	return nil
}
