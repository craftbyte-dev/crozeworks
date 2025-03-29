package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/crozeworks/cask"
	"github.com/craftbyte-dev/crozeworks/solera"
	"github.com/craftbyte-dev/crozeworks/units"
)

func init() {
	register("solera", command{
		summary: "a solera worked for years: what it yields, how old, and when its age settles",
		usage: "crozeworks solera [--scales N] [--butts N] [--cask NAME] [--fill F] [--share S] [--sacas N] " +
			"[--loss L] [--new-age A] [--years Y] [--every Y] [--json]",
		run: runSolera,
	})
	examples["solera"] = "crozeworks solera --scales 4 --butts 60 --share 1/4 --sacas 3 --years 40 --every 5"
}

// fraction reads a share written as 1/3, 0.33 or 33%.
func fraction(text string) (float64, error) {
	t := strings.TrimSpace(text)
	if a, b, ok := strings.Cut(t, "/"); ok {
		n, err1 := strconv.ParseFloat(strings.TrimSpace(a), 64)
		d, err2 := strconv.ParseFloat(strings.TrimSpace(b), 64)
		if err1 != nil || err2 != nil || d == 0 {
			return 0, fmt.Errorf("%q is not a fraction", text)
		}
		return n / d, nil
	}
	if p, ok := strings.CutSuffix(t, "%"); ok {
		v, err := strconv.ParseFloat(strings.TrimSpace(p), 64)
		if err != nil {
			return 0, fmt.Errorf("%q is not a percentage", text)
		}
		return v / 100, nil
	}
	v, err := strconv.ParseFloat(t, 64)
	if err != nil {
		return 0, fmt.Errorf("%q is not a share: write 1/3, 0.33 or 33%%", text)
	}
	return v, nil
}

func runSolera(e env, args []string) error {
	fs := flags("solera")
	override := unitsFlag(fs)
	scales := fs.Int("scales", 3, "rows: the solera and its criaderas together")
	butts := fs.Int("butts", 50, "casks in each scale")
	caskName := fs.String("cask", "butt", "the cask the scales are made of")
	fillText := fs.String("fill", "5/6", "how full each cask is kept, leaving room for the flor")
	shareText := fs.String("share", "1/3", "the share drawn from each scale at a saca")
	perYear := fs.Int("sacas", 1, "sacas a year")
	lossText := fs.String("loss", "3%", "the share lost to the air a year")
	newAgeText := fs.String("new-age", "1 year", "the age of the wine fed into the top scale")
	years := fs.Int("years", 30, "years to work the solera")
	every := fs.Int("every", 1, "a line every this many years")
	asJSON := fs.Bool("json", false, "write the years as JSON")
	if err := noFiles(fs, args); err != nil {
		return err
	}
	sys, err := system(*override, units.Metric)
	if err != nil {
		return err
	}
	entry, err := cask.Named(*caskName)
	if err != nil {
		return usagef("--cask: %v", err)
	}
	fill, err := fraction(*fillText)
	if err != nil || fill <= 0 || fill > 1 {
		return usagef("--fill: give a share of the cask, such as 5/6")
	}
	share, err := fraction(*shareText)
	if err != nil {
		return usagef("--share: %v", err)
	}
	loss, err := fraction(*lossText)
	if err != nil {
		return usagef("--loss: %v", err)
	}
	newAge, err := units.Parse(*newAgeText, units.Duration)
	if err != nil {
		return usagef("--new-age: %v", err)
	}
	if *butts < 1 {
		return usagef("--butts: each scale needs a cask")
	}
	if *years < 1 || *every < 1 {
		return usagef("--years and --every must be at least 1")
	}
	s := solera.System{Scales: *scales, Volume: float64(*butts) * entry.Volume() * fill, Share: share,
		PerYear: *perYear, Loss: loss, NewAge: newAge / units.Year, StartAge: newAge / units.Year}
	sacas, err := solera.Run(s, *years**perYear)
	if err != nil {
		return err
	}
	settled, ok := solera.Settled(sacas, s, 0.02)
	type year struct {
		Year    int     `json:"year"`
		Drawn   float64 `json:"drawn_l"`
		DrawAge float64 `json:"drawn_age_years"`
		Median  float64 `json:"solera_median_years"`
		Oldest  float64 `json:"oldest_hundredth_years"`
	}
	var rows []year
	drawn := 0.0
	for i, sc := range sacas {
		drawn += sc.Drawn
		if (i+1)%*perYear != 0 {
			continue
		}
		y := (i + 1) / *perYear
		if y%*every == 0 || y == *years {
			r := sc.Rows[0]
			rows = append(rows, year{Year: y, Drawn: round(drawn, 1), DrawAge: round(sc.DrawAge, 2),
				Median: round(r.Quantile(s, 0.5), 2), Oldest: round(r.Oldest(s, 0.01), 1)})
		}
		drawn = 0
	}
	if *asJSON {
		doc := map[string]any{"scales": s.Scales, "scale_l": round(s.Volume, 1), "steady_age_years": round(solera.Steady(s), 2),
			"years": rows}
		if ok {
			doc["settled_saca"] = settled
		}
		return writeJSON(e, doc)
	}
	fmt.Fprintf(e.stdout, "a solera of %d scales of %d %ss, %s a scale, drawn %s%% %d times a year\n", s.Scales, *butts,
		entry.Name, sys.Write(s.Volume, units.Volume), number(share*100, 1), s.PerYear)
	fmt.Fprintf(e.stdout, "  settles to wine of about %s drawn, before losses to the air\n", units.Age(solera.Steady(s)*units.Year))
	if ok {
		fmt.Fprintf(e.stdout, "  with the losses it settles at %s, within two percent from saca %d, year %s\n",
			units.Age(sacas[len(sacas)-1].DrawAge*units.Year), settled, number(float64(settled)/float64(s.PerYear), 1))
	} else {
		fmt.Fprintln(e.stdout, "  not yet settled at the end of the run")
	}
	fmt.Fprintln(e.stdout)
	t := newTable(e.stdout, "year", "drawn", "drawn age", "solera median", "oldest hundredth")
	for _, r := range rows {
		t.row(fmt.Sprint(r.Year), sys.Write(r.Drawn, units.Volume), number(r.DrawAge, 1)+" y", number(r.Median, 1)+" y",
			number(r.Oldest, 0)+" y")
	}
	t.flush()
	return nil
}
