package cli

import (
	"fmt"

	"github.com/craftbyte-dev/crozeworks/regauge"
	"github.com/craftbyte-dev/crozeworks/units"
	"github.com/craftbyte-dev/crozeworks/warehouse"
)

func init() {
	register("leaks", command{
		summary: "casks losing more than the angels' share between gauges, or gauged too full",
		usage:   "crozeworks leaks [--litres L] [--ratio R] [--all] [--on DATE] [--json] WAREHOUSE.json",
		run:     runLeaks,
	})
	examples["leaks"] = "crozeworks leaks --on 2025-03-01 examples/kilnbrae.json"
}

func runLeaks(e env, args []string) error {
	fs := flags("leaks")
	override := unitsFlag(fs)
	onText := onFlag(fs)
	litres := fs.Float64("litres", regauge.DefaultLimits.Litres, "litres a year beyond the expected loss to call a leak")
	ratio := fs.Float64("ratio", regauge.DefaultLimits.Ratio, "times the expected loss to call a leak")
	all := fs.Bool("all", false, "list sound casks as well")
	asJSON := fs.Bool("json", false, "write the verdicts as JSON")
	path, err := oneFile(fs, args)
	if err != nil {
		return err
	}
	on, err := onDate(*onText)
	if err != nil {
		return err
	}
	if *litres <= 0 || *ratio <= 1 {
		return usagef("--litres must be more than 0 and --ratio more than 1")
	}
	f, sys, err := loadWarehouse(path, *override)
	if err != nil {
		return err
	}
	limits := regauge.Limits{Litres: *litres, Ratio: *ratio}
	type row struct {
		ID       string  `json:"id"`
		Verdict  string  `json:"verdict"`
		From     string  `json:"from,omitempty"`
		To       string  `json:"to,omitempty"`
		Start    float64 `json:"start_l,omitempty"`
		Expected float64 `json:"expected_l,omitempty"`
		Actual   float64 `json:"actual_l,omitempty"`
		Excess   float64 `json:"excess_l_a_year,omitempty"`
	}
	var rows []row
	leaking, unchecked := 0, 0
	for _, c := range f.Casks {
		spans, err := regauge.Spans(f, c, on, c.Type.Stave)
		if err != nil {
			return err
		}
		if len(spans) == 0 {
			unchecked++
			continue
		}
		v, s := limits.JudgeCask(spans)
		if v == regauge.Sound {
			s = spans[len(spans)-1]
		}
		if v == regauge.Leaking {
			leaking++
		}
		if v == regauge.Sound && !*all {
			continue
		}
		rows = append(rows, row{ID: c.ID, Verdict: v.String(), From: s.From.Format(warehouse.DateLayout),
			To: s.To.Format(warehouse.DateLayout), Start: round(s.Start, 1), Expected: round(s.Expected, 1),
			Actual: round(s.Actual, 1), Excess: round(s.Excess(), 2)})
	}
	if *asJSON {
		if err := writeJSON(e, map[string]any{"warehouse": f.Name, "leaking": leaking, "unchecked": unchecked,
			"casks": rows}); err != nil {
			return err
		}
	} else {
		if len(rows) == 0 {
			fmt.Fprintln(e.stdout, "every gauged cask has lost about the angels' share")
		} else {
			t := newTable(e.stdout, "cask", "verdict", "from", "to", "started", "expected", "gauged", "beyond a year")
			for _, r := range rows {
				t.row(r.ID, r.Verdict, r.From, r.To, sys.Write(r.Start, units.Volume), sys.Write(r.Expected, units.Volume),
					sys.Write(r.Actual, units.Volume), sys.Write(r.Excess, units.Volume))
			}
			t.flush()
		}
		if unchecked > 0 {
			fmt.Fprintf(e.stdout, "\n%d casks have no gauge to check\n", unchecked)
		}
	}
	if leaking > 0 {
		return errFindings
	}
	return nil
}
