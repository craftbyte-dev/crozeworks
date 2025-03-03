package cli

import (
	"flag"
	"fmt"

	"github.com/craftbyte-dev/crozeworks/cask"
	"github.com/craftbyte-dev/crozeworks/mature"
	"github.com/craftbyte-dev/crozeworks/strength"
	"github.com/craftbyte-dev/crozeworks/svg"
	"github.com/craftbyte-dev/crozeworks/units"
	"github.com/craftbyte-dev/crozeworks/wood"
)

// OverOaked is the tannin index past which a spirit is at risk of tasting of little but
// wood.
const OverOaked = 75

func init() {
	register("mature", command{
		summary: "what the oak gives a cask's spirit year by year, with the angels' share",
		usage: "crozeworks mature CASK --strength S [--oak O] [--finish F] [--fill-number N] [--seasons P] " +
			"[--climate C --store S --floor F --month M] [--years Y] [--json] [--svg FILE]",
		run: runMature,
	})
	examples["mature"] = "crozeworks mature --cask hogshead --strength 63.5% --fill-number 2 --seasons bourbon --years 12"
}

// oakSpec is how a command is told what a cask's oak has to give.
type oakSpec struct {
	species, finish, seasons *string
	fill                     *int
}

func oakFlags(fs *flag.FlagSet) oakSpec {
	return oakSpec{
		species: fs.String("oak", "", "the oak, such as american white or french sessile (the cask's usual)"),
		finish:  fs.String("finish", "", "the toast or char, such as medium plus or char 3"),
		seasons: fs.String("seasons", "none", "what the cask held before: bourbon, sherry, wine, port, rum..."),
		fill:    fs.Int("fill-number", 1, "1 for a new cask, 2 for its first refill and so on"),
	}
}

// resolve works out the wood for a cask. A standard size brings its usual oak; spirit
// casks of American oak are charred and the rest toasted unless told otherwise.
func (o oakSpec) resolve(c cask.Cask, named string) (mature.Wood, error) {
	speciesName := *o.species
	if speciesName == "" {
		speciesName = "american white"
		if e, err := cask.Named(named); err == nil && named != "" {
			speciesName = e.Wood
		}
	}
	s, err := wood.Named(speciesName)
	if err != nil {
		return mature.Wood{}, usagef("--oak: %v", err)
	}
	finishText := *o.finish
	if finishText == "" {
		finishText = "medium"
		if s.Name == "american white" {
			finishText = "char 3"
		}
	}
	f, err := wood.ParseFinish(finishText)
	if err != nil {
		return mature.Wood{}, usagef("--finish: %v", err)
	}
	if *o.fill < 1 {
		return mature.Wood{}, usagef("--fill-number: the first fill is 1")
	}
	w := mature.Wood{Species: s, Finish: f, Fill: *o.fill, Seasons: *o.seasons, Ratio: c.SurfaceRatio()}
	if *o.fill == 1 && *o.seasons != "none" && *o.seasons != "" {
		return w, usagef("--seasons: a first fill has held nothing before")
	}
	if err := w.Validate(); err != nil {
		return w, err
	}
	return w, nil
}

func runMature(e env, args []string) error {
	fs := flags("mature")
	spec := caskFlags(fs)
	where := placeFlags(fs)
	oakOpts := oakFlags(fs)
	override := unitsFlag(fs)
	strText := fs.String("strength", "", "the strength filled at")
	years := fs.Float64("years", 12, "how many years to follow the cask")
	asJSON := fs.Bool("json", false, "write the years as JSON")
	svgPath := fs.String("svg", "", "also draw the years into this SVG file")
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
	if *strText == "" {
		return usagef("give the --strength the cask was filled at")
	}
	abv, err := strength.Parse(*strText)
	if err != nil {
		return usagef("--strength: %v", err)
	}
	if *years <= 0 || *years > 60 {
		return usagef("--years: follow a cask for up to 60 years")
	}
	days := int(*years*365.25 + 0.5)
	states, err := mature.Evaporate(mature.From(c, staveT, w.Fill), strength.FromStrength(c.Volume()*0.99, abv),
		p.Air(), mature.DefaultRates, days, 365.25)
	if err != nil {
		return err
	}
	drawn, err := mature.Draw(w, p.Air(), abv, days, 365.25)
	if err != nil {
		return err
	}
	if *svgPath != "" {
		yrs := make([]float64, len(drawn))
		idx := map[string][]float64{}
		names := []string{"colour", "vanilla", "coconut", "tannin", "sweet", "contents"}
		var vol, abvs []float64
		for i, x := range drawn {
			yrs[i] = x.Day / 365.25
			for j, v := range []float64{x.Colour, x.Vanillin, x.Lactone, x.Tannin, x.Sweet, x.Contents} {
				idx[names[j]] = append(idx[names[j]], v)
			}
			vol = append(vol, units.In(states[i].Volume(), units.Volume, sys.Volume))
			abvs = append(abvs, states[i].Strength()*100)
		}
		var series []svg.Series
		for _, n := range names {
			if n == "contents" && w.Fill == 1 {
				continue
			}
			series = append(series, svg.Series{Name: n, X: yrs, Y: idx[n]})
		}
		doc := svg.Panels(fmt.Sprintf("%s of %s oak, %s", c.Name, w.Species.Name, w.Finish), "years", []svg.Panel{
			{YLabel: "what the oak has given", Series: series},
			{YLabel: "volume, " + sys.Volume, Series: []svg.Series{{Name: "volume", X: yrs, Y: vol}}},
			{YLabel: "strength, %", Series: []svg.Series{{Name: "strength", X: yrs, Y: abvs}}},
		})
		if err := writeFile(*svgPath, doc); err != nil {
			return err
		}
	}
	if *asJSON {
		rows := make([]map[string]float64, len(drawn))
		for i, x := range drawn {
			rows[i] = map[string]float64{"day": x.Day, "volume_l": round(states[i].Volume(), 2),
				"strength": round(states[i].Strength(), 4), "colour": round(x.Colour, 1),
				"vanillin": round(x.Vanillin, 1), "lactone": round(x.Lactone, 1), "tannin": round(x.Tannin, 1),
				"sweet": round(x.Sweet, 1), "contents": round(x.Contents, 1), "cleaned": round(x.Cleaned, 3)}
		}
		return writeJSON(e, map[string]any{"cask": c.Name, "oak": w.Species.Name, "finish": w.Finish.String(),
			"fill": w.Fill, "seasons": w.Seasons, "years": rows})
	}
	fill := "new"
	if w.Fill > 1 {
		fill = fmt.Sprintf("fill %d, last held %s", w.Fill, w.Seasons)
	}
	fmt.Fprintf(e.stdout, "%s of %s oak, %s, %s; %s at %s in %s\n", c.Name, w.Species.Name, w.Finish, fill,
		sys.Write(c.Volume()*0.99, units.Volume), strength.Percent(abv), p.Year.Where)
	t := newTable(e.stdout, "age", "volume", "strength", "colour", "vanilla", "coconut", "tannin", "sweet",
		"contents", "cleaned")
	for i, x := range drawn {
		t.row(units.Age(x.Day), sys.Write(states[i].Volume(), units.Volume), strength.Percent(states[i].Strength()),
			number(x.Colour, 0), number(x.Vanillin, 0), number(x.Lactone, 0), number(x.Tannin, 0),
			number(x.Sweet, 0), number(x.Contents, 0), number(x.Cleaned*100, 0)+"%")
	}
	t.flush()
	for _, x := range drawn {
		if x.Cleaned >= 0.9 {
			fmt.Fprintf(e.stdout, "\nthe new make character is nine tenths gone by %s\n", units.Age(x.Day))
			break
		}
	}
	for _, x := range drawn {
		if x.Tannin >= OverOaked {
			fmt.Fprintf(e.stdout, "tannin passes %d by %s: watch it for over oaking\n", OverOaked, units.Age(x.Day))
			break
		}
	}
	fmt.Fprintln(e.stdout, "indices are against what a new raw American barrel gives of each in full")
	return nil
}
