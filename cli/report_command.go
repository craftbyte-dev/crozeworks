package cli

import (
	"fmt"
	"strings"

	"github.com/craftbyte-dev/crozeworks/lint"
	"github.com/craftbyte-dev/crozeworks/regauge"
	"github.com/craftbyte-dev/crozeworks/stock"
	"github.com/craftbyte-dev/crozeworks/strength"
	"github.com/craftbyte-dev/crozeworks/units"
)

func init() {
	register("report", command{
		summary: "a Markdown report on a warehouse: its stock, casks to look at, coming of age and due a sample",
		usage:   "crozeworks report [--on DATE] [--age A] [--sample-every A] [--out FILE] WAREHOUSE.json",
		run:     runReport,
	})
	examples["report"] = "crozeworks report --on 2025-03-01 examples/kilnbrae.json"
}

func runReport(e env, args []string) error {
	fs := flags("report")
	override := unitsFlag(fs)
	onText := onFlag(fs)
	out := fs.String("out", "", "write the report to this file rather than the output")
	ageText := fs.String("age", "10 years", "the age casks are bottled at, for the casks coming of age")
	everyText := fs.String("sample-every", "1 year", "how often casks are sampled, for the casks due a sample")
	toText := fs.String("to", "46%", "the bottling strength, for the casks coming of age")
	bottleText := fs.String("bottle", "70 cl", "the bottle size, for the casks coming of age")
	years := fs.Int("years", 5, "years to forecast the stock")
	path, err := oneFile(fs, args)
	if err != nil {
		return err
	}
	on, err := onDate(*onText)
	if err != nil {
		return err
	}
	age, err := units.Parse(*ageText, units.Duration)
	if err != nil || age < 0 {
		return usagef("--age: give an age such as 12 years")
	}
	every, err := units.Positive(*everyText, units.Duration)
	if err != nil {
		return usagef("--sample-every: %v", err)
	}
	to, err := strength.Parse(*toText)
	if err != nil {
		return usagef("--to: %v", err)
	}
	bottle, err := units.Positive(*bottleText, units.Volume)
	if err != nil {
		return usagef("--bottle: %v", err)
	}
	if *years < 1 || *years > 50 {
		return usagef("--years: forecast 1 to 50 years")
	}
	f, sys, err := loadWarehouse(path, *override)
	if err != nil {
		return err
	}
	es, err := stock.All(f, on)
	if err != nil {
		return err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", f.Name)
	fmt.Fprintf(&b, "A %s store of %d floors in %s, reported on %s.\n\n", f.Store.Name, f.Floors, f.Climate.Where,
		on.Format("2 January 2006"))
	tot := stock.Sum(es)
	filled := 0.0
	for _, est := range es {
		filled += est.Cask.Volume
	}
	fmt.Fprintf(&b, "## Stock\n\n")
	fmt.Fprintf(&b, "%d casks hold an estimated %s, %s litres of pure alcohol, from %s filled.\n\n", tot.Casks,
		sys.Write(tot.Volume, units.Volume), number(tot.Alcohol, 1), sys.Write(filled, units.Volume))
	b.WriteString("| cask | size | age | estimate | strength | from |\n|---|---|---|---:|---:|---|\n")
	for _, est := range es {
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s |\n", est.Cask.ID, est.Cask.Type.Name, units.Age(est.Age()),
			sys.Write(est.Volume, units.Volume), strength.Percent(est.Strength), est.Base)
	}
	b.WriteString("\n## Casks to look at\n\n")
	flagged := 0
	for _, c := range f.Casks {
		spans, err := regauge.Spans(f, c, on, c.Type.Stave)
		if err != nil {
			return err
		}
		v, s := regauge.DefaultLimits.JudgeCask(spans)
		if v == regauge.Sound {
			continue
		}
		flagged++
		fmt.Fprintf(&b, "- %s is %s: %s gauged against %s expected on %s.\n", c.ID, v, sys.Write(s.Actual, units.Volume),
			sys.Write(s.Expected, units.Volume), s.To.Format("2 January 2006"))
	}
	if flagged == 0 {
		b.WriteString("Every gauged cask has lost about the angels' share.\n")
	}
	plan, err := stock.Plan(f, on, stock.Bottling{Age: age, Strength: to, Bottle: bottle})
	if err != nil {
		return err
	}
	fmt.Fprintf(&b, "\n## Coming of age\n\nCasks reaching %s in the year from %s, at %s in %s bottles:\n\n",
		units.Age(age), on.Format("2 January 2006"), strength.Percent(to), sys.Show(bottle, units.Volume, 2))
	due := 0
	for _, r := range plan {
		if r.On.After(on.AddDate(1, 0, 0)) {
			continue
		}
		due++
		fmt.Fprintf(&b, "- %s on %s: %s at %s, %d bottles\n", r.Cask.ID, r.On.Format("2 January 2006"),
			sys.Write(r.Volume, units.Volume), strength.Percent(r.Strength), r.Bottles)
	}
	if due == 0 {
		b.WriteString("None.\n")
	}
	fmt.Fprintf(&b, "\n## Samples due\n\n")
	waiting := stock.Due(f, on, every)
	if len(waiting) == 0 {
		fmt.Fprintf(&b, "Every cask has been sampled within %s.\n", units.Age(every))
	} else {
		ids := make([]string, len(waiting))
		for i, c := range waiting {
			ids[i] = c.ID
		}
		fmt.Fprintf(&b, "%d casks unsampled for %s or more: %s.\n", len(waiting), units.Age(every), strings.Join(ids, ", "))
	}
	points, err := stock.Forecast(f, on, *years)
	if err != nil {
		return err
	}
	last := points[len(points)-1]
	fmt.Fprintf(&b, "\n## Forecast\n\nWith nothing bottled or added, by %s the stock would be %s holding %s litres "+
		"of pure alcohol; the angels take %s%% of today's alcohol in %d years.\n", last.Date.Format("2 January 2006"),
		sys.Write(last.Volume, units.Volume), number(last.Alcohol, 1), number(stock.Share(points)*100, 1), *years)
	b.WriteString("\n## Lint\n\n")
	found := lint.Check(f, on, lint.DefaultRules)
	if len(found) == 0 {
		b.WriteString("Nothing to look at.\n")
	}
	for _, g := range found {
		who := "the warehouse"
		if g.Cask != "" {
			who = g.Cask
		}
		fmt.Fprintf(&b, "- %s, %s: %s.\n", g.Level, who, g.Message)
	}
	if *out != "" {
		return writeFile(*out, b.String())
	}
	fmt.Fprint(e.stdout, b.String())
	return nil
}
