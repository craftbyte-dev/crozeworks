package cli

import (
	"fmt"

	"github.com/craftbyte-dev/crozeworks/mature"
	"github.com/craftbyte-dev/crozeworks/strength"
	"github.com/craftbyte-dev/crozeworks/svg"
	"github.com/craftbyte-dev/crozeworks/units"
)

func init() {
	register("evaporate", command{
		summary: "the angels' share: a cask's volume and strength year by year where it lies",
		usage: "crozeworks evaporate CASK --strength S [--fill V] [--fill-number N] [--climate C] " +
			"[--store S] [--floor F] [--month M] [--years Y] [--monthly] [--json] [--svg FILE]",
		run: runEvaporate,
	})
	examples["evaporate"] = "crozeworks evaporate --cask barrel --strength 62.5% --climate kentucky --store rickhouse --floor 6 --years 6"
}

func runEvaporate(e env, args []string) error {
	fs := flags("evaporate")
	spec := caskFlags(fs)
	where := placeFlags(fs)
	override := unitsFlag(fs)
	strText := fs.String("strength", "", "the strength filled at, such as 63.5% or 125 proof")
	fillText := fs.String("fill", "", "how much was filled (the cask less a one percent ullage)")
	fillNumber := fs.Int("fill-number", 1, "1 for a new cask, whose dry oak soaks up spirit; 2 or more for a refill")
	years := fs.Float64("years", 10, "how many years to follow the cask")
	monthly := fs.Bool("monthly", false, "a line a month rather than a year")
	asJSON := fs.Bool("json", false, "write the years as JSON, in litres")
	svgPath := fs.String("svg", "", "also draw the volume and strength into this SVG file")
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
	if *strText == "" {
		return usagef("give the --strength the cask was filled at")
	}
	abv, err := strength.Parse(*strText)
	if err != nil {
		return usagef("--strength: %v", err)
	}
	fill := c.Volume() * 0.99
	if *fillText != "" {
		if fill, err = units.Positive(*fillText, units.Volume); err != nil {
			return usagef("--fill: %v", err)
		}
	}
	if *years <= 0 || *years > 60 {
		return usagef("--years: follow a cask for up to 60 years")
	}
	if *fillNumber < 1 {
		return usagef("--fill-number: the first fill is 1")
	}
	interval := 365.25
	if *monthly {
		interval = 365.25 / 12
	}
	m := mature.From(c, staveT, *fillNumber)
	states, err := mature.Evaporate(m, strength.FromStrength(fill, abv), p.Air(), mature.DefaultRates,
		int(*years*365.25+0.5), interval)
	if err != nil {
		return err
	}
	first := states[0]
	if *svgPath != "" {
		var yrs, vol, abvs []float64
		for _, s := range states {
			yrs = append(yrs, s.Day/365.25)
			vol = append(vol, units.In(s.Volume(), units.Volume, sys.Volume))
			abvs = append(abvs, s.Strength()*100)
		}
		doc := svg.Panels(fmt.Sprintf("%s on floor %d of a %s store, %s", c.Name, p.Floor, p.Store.Name, p.Year.Name),
			"years", []svg.Panel{
				{YLabel: "volume, " + sys.Volume, Series: []svg.Series{{Name: "volume", X: yrs, Y: vol}}},
				{YLabel: "strength, %", Series: []svg.Series{{Name: "strength", X: yrs, Y: abvs}}},
			})
		if err := writeFile(*svgPath, doc); err != nil {
			return err
		}
	}
	if *asJSON {
		rows := make([]map[string]float64, len(states))
		for i, s := range states {
			rows[i] = map[string]float64{"day": s.Day, "volume_l": round(s.Volume(), 2),
				"strength": round(s.Strength(), 4), "alcohol_lpa": round(s.Mix.Alcohol(), 2),
				"soaked_l": round(s.Soaked, 2)}
		}
		return writeJSON(e, map[string]any{"cask": c.Name, "climate": p.Year.Name, "store": p.Store.Name,
			"floor": p.Floor, "states": rows})
	}
	fmt.Fprintf(e.stdout, "%s filled with %s at %s, floor %d of a %s store in %s\n", c.Name,
		sys.Write(fill, units.Volume), strength.Percent(abv), p.Floor, p.Store.Name, p.Year.Where)
	if m.Soak > 0 {
		fmt.Fprintf(e.stdout, "  a new cask: its dry oak will soak up about %s\n", sys.Write(m.Soak, units.Volume))
	}
	t := newTable(e.stdout, "age", "volume", "strength", "alcohol", "lost", "this year")
	prev := first
	for _, s := range states {
		lost := 1 - s.Volume()/first.Volume()
		step := 0.0
		if prev.Volume() > 0 {
			step = 1 - s.Volume()/prev.Volume()
		}
		t.row(units.Age(s.Day), sys.Write(s.Volume(), units.Volume), strength.Percent(s.Strength()),
			number(s.Mix.Alcohol(), 1)+" lpa", number(lost*100, 1)+"%", number(step*100, 1)+"%")
		prev = s
	}
	t.flush()
	return nil
}
