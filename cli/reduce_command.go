package cli

import (
	"fmt"

	"github.com/craftbyte-dev/crozeworks/blend"
	"github.com/craftbyte-dev/crozeworks/duty"
	"github.com/craftbyte-dev/crozeworks/strength"
	"github.com/craftbyte-dev/crozeworks/units"
)

func init() {
	register("reduce", command{
		summary: "the water to bring spirit down to bottling strength, in stages, and the bottles it fills",
		usage: "crozeworks reduce --volume V --strength S --to T [--stage P] [--bottle B] " +
			"[--rate R --per lpa|pg --currency C] [--json]",
		run: runReduce,
	})
	examples["reduce"] = "crozeworks reduce --volume 639l --strength 60.7% --to 46% --bottle 70cl"
}

func runReduce(e env, args []string) error {
	fs := flags("reduce")
	override := unitsFlag(fs)
	volText := fs.String("volume", "", "the spirit to reduce")
	strText := fs.String("strength", "", "its strength")
	toText := fs.String("to", "", "the strength to bring it to")
	stage := fs.Float64("stage", 5, "the most points of strength to take off in one stage")
	bottleText := fs.String("bottle", "70 cl", "the bottle size")
	rate := fs.Float64("rate", 0, "a duty rate, to give the duty on each bottle")
	perText := fs.String("per", "lpa", "what the rate is charged on: lpa or pg")
	currency := fs.String("currency", "", "the currency of the rate")
	asJSON := fs.Bool("json", false, "write the result as JSON")
	if err := noFiles(fs, args); err != nil {
		return err
	}
	sys, err := system(*override, units.Metric)
	if err != nil {
		return err
	}
	vol, err := units.Positive(*volText, units.Volume)
	if err != nil {
		return usagef("--volume: %v", err)
	}
	from, err := strength.Parse(*strText)
	if err != nil {
		return usagef("--strength: %v", err)
	}
	to, err := strength.Parse(*toText)
	if err != nil {
		return usagef("--to: %v", err)
	}
	bottle, err := units.Positive(*bottleText, units.Volume)
	if err != nil {
		return usagef("--bottle: %v", err)
	}
	if *stage <= 0 {
		return usagef("--stage: take off some points a stage")
	}
	var scheme duty.Scheme
	if *rate != 0 {
		basis, err := duty.BasisNamed(*perText)
		if err != nil {
			return usagef("--per: %v", err)
		}
		if scheme, err = duty.Flat(*rate, basis, *currency); err != nil {
			return usagef("--rate: %v", err)
		}
	}
	water, result, err := blend.Water(vol, from, to)
	if err != nil {
		return err
	}
	steps, err := blend.Stages(vol, from, to, *stage/100)
	if err != nil {
		return err
	}
	n, left, err := blend.Bottles(result, bottle)
	if err != nil {
		return err
	}
	perBottle := 0.0
	if *rate != 0 {
		perBottle, _ = scheme.Spirit(bottle, to, 0)
	}
	if *asJSON {
		doc := map[string]any{"water_l": round(water, 2), "volume_l": round(result, 2), "stages": len(steps),
			"bottles": n, "left_l": round(left, 3)}
		if *rate != 0 {
			doc["duty_per_bottle"] = round(perBottle, 2)
		}
		return writeJSON(e, doc)
	}
	fmt.Fprintf(e.stdout, "%s at %s brought to %s:\n", sys.Write(vol, units.Volume), strength.Percent(from),
		strength.Percent(to))
	fmt.Fprintf(e.stdout, "  add %s of water to make %s\n", sys.Write(water, units.Volume), sys.Write(result, units.Volume))
	fmt.Fprintf(e.stdout, "  that is %s more water than the volumes differ by: the shrink of mixing\n",
		sys.Show(water-(result-vol), units.Volume, 2))
	fmt.Fprintf(e.stdout, "  fills %d bottles of %s with %s over\n", n, sys.Show(bottle, units.Volume, 2),
		sys.Show(left, units.Volume, 2))
	if *rate != 0 {
		money := number(perBottle, 2)
		if *currency != "" {
			money += " " + *currency
		}
		fmt.Fprintf(e.stdout, "  duty %s a bottle\n", money)
	}
	if len(steps) > 1 {
		fmt.Fprintf(e.stdout, "\nin %d stages, resting the spirit between each:\n", len(steps))
		t := newTable(e.stdout, "stage", "from", "to", "add", "makes")
		for i, s := range steps {
			t.row(fmt.Sprint(i+1), strength.Percent(s.From), strength.Percent(s.To), sys.Write(s.Water, units.Volume),
				sys.Write(s.Volume, units.Volume))
		}
		t.flush()
	}
	return nil
}
