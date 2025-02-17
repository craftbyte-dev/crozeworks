package cli

import (
	"fmt"

	"github.com/craftbyte-dev/crozeworks/gauge"
	"github.com/craftbyte-dev/crozeworks/strength"
	"github.com/craftbyte-dev/crozeworks/units"
)

func init() {
	register("dip", command{
		summary: "what is in a part filled cask from a wet or dry dip, and the alcohol in it",
		usage: "crozeworks dip CASK (--wet W | --dry D) [--position side|head] " +
			"[--strength S | --apparent A --temperature T] [--json] [--svg FILE]",
		run: runDip,
	})
	examples["dip"] = "crozeworks dip --cask hogshead --wet 410mm --apparent 62.4% --temperature 14C"
}

func runDip(e env, args []string) error {
	fs := flags("dip")
	spec := caskFlags(fs)
	override := unitsFlag(fs)
	wetText := fs.String("wet", "", "how deep the rod came out wet, from the bottom stave")
	dryText := fs.String("dry", "", "how far down from the top stave to the liquid")
	posText := fs.String("position", "side", "side (bung up) or head (standing)")
	strText := fs.String("strength", "", "the spirit's true strength at 20 C, such as 63.5%")
	appText := fs.String("apparent", "", "the alcoholometer reading, with --temperature")
	tempText := fs.String("temperature", "", "the spirit's temperature when read")
	asJSON := fs.Bool("json", false, "write the result as JSON, in litres")
	svgPath := fs.String("svg", "", "also draw the cask and its contents into this SVG file")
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
	pos, err := gauge.PositionNamed(*posText)
	if err != nil {
		return usagef("--position: %v", err)
	}
	if (*wetText == "") == (*dryText == "") {
		return usagef("give one of --wet or --dry")
	}
	var wet float64
	if *wetText != "" {
		if wet, err = units.Parse(*wetText, units.Length); err != nil {
			return usagef("--wet: %v", err)
		}
	} else {
		dry, err := units.Parse(*dryText, units.Length)
		if err != nil {
			return usagef("--dry: %v", err)
		}
		wet = gauge.Depth(c, pos) - dry
		if wet < 0 {
			return fmt.Errorf("a dry dip of %s is deeper than the cask", sys.Write(dry, units.Length))
		}
	}
	g, err := gauge.Dip(c, pos, wet)
	if err != nil {
		return err
	}
	abv, offset, err := readStrength(*strText, *appText, *tempText)
	if err != nil {
		return err
	}
	if *svgPath != "" {
		if pos == gauge.OnHead {
			return usagef("--svg draws a cask lying bung up; it has no drawing of one on its head")
		}
		if err := drawCask(spec, c, wet, *svgPath); err != nil {
			return err
		}
	}
	if *asJSON {
		doc := map[string]any{"cask": c.Name, "position": pos.String(), "wet_mm": round(wet*1000, 1),
			"contents_l": round(g.Contents, 2), "ullage_l": round(g.Ullage, 2), "full": round(g.Full, 4)}
		if abv > 0 {
			doc["strength"] = round(abv, 4)
			doc["alcohol_lpa"] = round(strength.Alcohol(g.Contents, abv), 2)
		}
		return writeJSON(e, doc)
	}
	fmt.Fprintf(e.stdout, "%s %s, wet dip %s:\n", c.Name, pos, sys.Write(wet, units.Length))
	fmt.Fprintf(e.stdout, "  holds %s, %s%% full\n", sys.Write(g.Contents, units.Volume), number(g.Full*100, 1))
	fmt.Fprintf(e.stdout, "  ullage %s of %s\n", sys.Write(g.Ullage, units.Volume), sys.Write(c.Volume(), units.Volume))
	if abv > 0 {
		if offset != 0 {
			fmt.Fprintf(e.stdout, "  the reading corrects to %s at 20 C (%s %s)\n", strength.Percent(abv),
				signed(-offset*100, 1), "points")
		}
		fmt.Fprintf(e.stdout, "  at %s that is %s litres of pure alcohol, %s proof gallons\n", strength.Percent(abv),
			number(strength.Alcohol(g.Contents, abv), 2),
			number(strength.ProofGallons(g.Contents/units.USGallon, abv), 2))
	}
	return nil
}

// readStrength reads a true strength, or an apparent one corrected for its temperature.
// It returns zero when neither is given, and how far an apparent reading was out.
func readStrength(trueText, apparentText, tempText string) (abv, offset float64, err error) {
	switch {
	case trueText != "" && apparentText != "":
		return 0, 0, usagef("give --strength or --apparent, not both")
	case trueText != "":
		if tempText != "" {
			return 0, 0, usagef("--temperature goes with --apparent; --strength is already at 20 C")
		}
		abv, err = strength.Parse(trueText)
		if err != nil {
			return 0, 0, usagef("--strength: %v", err)
		}
		return abv, 0, nil
	case apparentText != "":
		if tempText == "" {
			return 0, 0, usagef("--apparent needs the --temperature it was read at")
		}
		r := strength.Reading{}
		if r.Apparent, err = strength.Parse(apparentText); err != nil {
			return 0, 0, usagef("--apparent: %v", err)
		}
		if r.Temperature, err = units.Parse(tempText, units.Temperature); err != nil {
			return 0, 0, usagef("--temperature: %v", err)
		}
		return r.Correct()
	case tempText != "":
		return 0, 0, usagef("--temperature goes with --apparent")
	}
	return 0, 0, nil
}

// signed writes a number with its sign, never as -0.
func signed(v float64, decimals int) string {
	s := number(v, decimals)
	if s[0] != '-' && number(0, decimals) != s {
		s = "+" + s
	}
	return s
}
