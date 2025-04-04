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
		summary: "a Markdown report on a warehouse: its stock, the casks to look at, and what lint found",
		usage:   "crozeworks report [--on DATE] [--out FILE] WAREHOUSE.json",
		run:     runReport,
	})
	examples["report"] = "crozeworks report --on 2025-03-01 examples/kilnbrae.json"
}

func runReport(e env, args []string) error {
	fs := flags("report")
	override := unitsFlag(fs)
	onText := onFlag(fs)
	out := fs.String("out", "", "write the report to this file rather than the output")
	path, err := oneFile(fs, args)
	if err != nil {
		return err
	}
	on, err := onDate(*onText)
	if err != nil {
		return err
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
