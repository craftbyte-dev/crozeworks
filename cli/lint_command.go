package cli

import (
	"fmt"

	"github.com/craftbyte-dev/crozeworks/lint"
	"github.com/craftbyte-dev/crozeworks/units"
)

func init() {
	register("lint", command{
		summary: "look over warehouse files for leaky oak, odd fills, stacking and overdue gauges",
		usage:   "crozeworks lint [--on DATE] [--overdue A] [--json] WAREHOUSE.json...",
		run:     runLint,
	})
	examples["lint"] = "crozeworks lint --on 2025-03-01 examples/kilnbrae.json"
}

func runLint(e env, args []string) error {
	fs := flags("lint")
	onText := onFlag(fs)
	overdueText := fs.String("overdue", "5 years", "how long without a gauge before a regauge is due")
	asJSON := fs.Bool("json", false, "write the findings as JSON")
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return usagef("give at least one warehouse file")
	}
	on, err := onDate(*onText)
	if err != nil {
		return err
	}
	rules := lint.DefaultRules
	if rules.Overdue, err = units.Positive(*overdueText, units.Duration); err != nil {
		return usagef("--overdue: %v", err)
	}
	type found struct {
		File    string `json:"file"`
		Level   string `json:"level"`
		Cask    string `json:"cask,omitempty"`
		Message string `json:"message"`
	}
	var all []found
	warnings := 0
	for _, path := range files {
		f, _, err := loadWarehouse(path, "")
		if err != nil {
			return err
		}
		got := lint.Check(f, on, rules)
		warnings += lint.Warnings(got)
		for _, g := range got {
			all = append(all, found{File: path, Level: g.Level.String(), Cask: g.Cask, Message: g.Message})
		}
		if *asJSON {
			continue
		}
		if len(got) == 0 {
			fmt.Fprintf(e.stdout, "%s: nothing to look at\n", path)
			continue
		}
		for _, g := range got {
			where := path
			if g.Cask != "" {
				where += ": " + g.Cask
			}
			fmt.Fprintf(e.stdout, "%s: %s: %s\n", where, g.Level, g.Message)
		}
	}
	if *asJSON {
		if all == nil {
			all = []found{}
		}
		if err := writeJSON(e, map[string]any{"warnings": warnings, "findings": all}); err != nil {
			return err
		}
	}
	if warnings > 0 {
		return errFindings
	}
	return nil
}
