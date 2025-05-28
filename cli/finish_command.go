package cli

import (
	"fmt"
	"strings"

	"github.com/craftbyte-dev/crozeworks/cask"
	"github.com/craftbyte-dev/crozeworks/mature"
	"github.com/craftbyte-dev/crozeworks/strength"
	"github.com/craftbyte-dev/crozeworks/units"
	"github.com/craftbyte-dev/crozeworks/wood"
)

func init() {
	register("finish", command{
		summary: "what a finishing cask adds after the first: a sherry octave, a port pipe, a wine barrique",
		usage: "crozeworks finish CASK [--fill-number N --seasons P] --years Y --into SIZE [--into-seasons P] " +
			"[--into-fill N] [--months M] [--strength S] [--climate C --store S --floor F] [--json]",
		run: runFinish,
	})
	examples["finish"] = "crozeworks finish --cask hogshead --fill-number 2 --seasons bourbon --years 10 --into octave --months 12"
}

func runFinish(e env, args []string) error {
	fs := flags("finish")
	spec := caskFlags(fs)
	where := placeFlags(fs)
	oakOpts := oakFlags(fs)
	strText := fs.String("strength", "63.5%", "the strength filled at")
	years := fs.Float64("years", 10, "years in the first cask")
	into := fs.String("into", "", "the finishing cask, a standard size")
	intoSeasons := fs.String("into-seasons", "", "what the finishing cask held before (its usual)")
	intoFill := fs.Int("into-fill", 2, "the finishing cask's fill number")
	months := fs.Float64("months", 12, "months in the finishing cask")
	asJSON := fs.Bool("json", false, "write the result as JSON")
	if err := noFiles(fs, args); err != nil {
		return err
	}
	c, err := spec.resolve()
	if err != nil {
		return err
	}
	p, err := where.resolve()
	if err != nil {
		return err
	}
	first, err := oakOpts.resolve(c, *spec.name)
	if err != nil {
		return err
	}
	abv, err := strength.Parse(*strText)
	if err != nil {
		return usagef("--strength: %v", err)
	}
	if *into == "" {
		return usagef("give the finishing cask with --into")
	}
	fc, err := cask.Named(*into)
	if err != nil {
		return usagef("--into: %v", err)
	}
	if *years <= 0 || *years > 50 || *months <= 0 || *months > 120 {
		return usagef("--years must be 0 to 50 and --months 0 to 120, more than none")
	}
	if *intoFill < 1 {
		return usagef("--into-fill: the first fill is 1")
	}
	seasons := *intoSeasons
	if seasons == "" {
		seasons = map[string]string{"butt": "sherry", "octave": "sherry", "puncheon": "sherry", "pipe": "port",
			"drum": "madeira", "barrique": "wine", "piece": "wine", "barrel": "bourbon", "hogshead": "bourbon",
			"quarter": "bourbon"}[fc.Name]
		if seasons == "" {
			seasons = "none"
		}
	}
	species, _ := wood.Named(fc.Wood)
	finishName := "medium"
	if species.Name == "american white" {
		finishName = "char 3"
	}
	ff, _ := wood.ParseFinish(finishName)
	second := mature.Wood{Species: species, Finish: ff, Fill: *intoFill, Seasons: seasons, Ratio: fc.SurfaceRatio()}
	if second.Fill == 1 {
		second.Seasons = "none"
	}
	if err := second.Validate(); err != nil {
		return usagef("--into-seasons: %v", err)
	}
	firstDays := int(*years*365.25 + 0.5)
	secondDays := int(*months*365.25/12 + 0.5)
	air := p.Air()
	later := p
	later.Start += float64(firstDays)
	stages := []mature.Stage{{Wood: first, Air: air, Days: firstDays}, {Wood: second, Air: later.Air(), Days: secondDays}}
	shares, err := mature.Shares(stages, abv)
	if err != nil {
		return err
	}
	total := shares[0].Add(shares[1])
	share := func(part, whole float64) float64 {
		if whole == 0 {
			return 0
		}
		return part / whole
	}
	if *asJSON {
		row := func(x mature.Extract) map[string]float64 {
			return map[string]float64{"colour": round(x.Colour, 1), "vanilla": round(x.Vanillin, 1),
				"tannin": round(x.Tannin, 1), "sweet": round(x.Sweet, 1), "contents": round(x.Contents, 1)}
		}
		return writeJSON(e, map[string]any{"first": row(shares[0]), "finish": row(shares[1]), "total": row(total),
			"finish_share_of_colour": round(share(shares[1].Colour, total.Colour), 3)})
	}
	fmt.Fprintf(e.stdout, "%s in %s %s of %s oak, then %s in %s %s that held %s\n", units.Age(*years*units.Year),
		an(c.Name), c.Name, first.Species.Name, units.Age(*months*units.Year/12), an(fc.Name), fc.Name, second.Seasons)
	t := newTable(e.stdout, "", "colour", "vanilla", "tannin", "sweet", "contents")
	for _, r := range []struct {
		name string
		x    mature.Extract
	}{{"first cask", shares[0]}, {"finish", shares[1]}, {"together", total}} {
		t.row(r.name, number(r.x.Colour, 0), number(r.x.Vanillin, 0), number(r.x.Tannin, 0), number(r.x.Sweet, 0),
			number(r.x.Contents, 0))
	}
	t.flush()
	fmt.Fprintf(e.stdout, "\nthe finish gives %s%% of the colour and %s%% of what the casks held before\n",
		number(share(shares[1].Colour, total.Colour)*100, 0), number(share(shares[1].Contents, total.Contents)*100, 0))
	return nil
}

// an is the article for a word.
func an(word string) string {
	if word != "" && strings.ContainsRune("aeiou", rune(word[0])) {
		return "an"
	}
	return "a"
}
