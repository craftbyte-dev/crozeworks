package cli

import (
	"fmt"

	"github.com/craftbyte-dev/crozeworks/stock"
	"github.com/craftbyte-dev/crozeworks/units"
	"github.com/craftbyte-dev/crozeworks/warehouse"
)

func init() {
	register("sample", command{
		summary: "casks due a nosing sample, and what a round of samples takes from the warehouse",
		usage:   "crozeworks sample [--every A] [--draw V] [--on DATE] [--json] WAREHOUSE.json",
		run:     runSample,
	})
	examples["sample"] = "crozeworks sample --every 2y --on 2025-03-01 examples/kilnbrae.json"
}

func runSample(e env, args []string) error {
	fs := flags("sample")
	override := unitsFlag(fs)
	onText := onFlag(fs)
	everyText := fs.String("every", "1 year", "how often each cask is sampled")
	drawText := fs.String("draw", "0.2 l", "how much a sample takes")
	asJSON := fs.Bool("json", false, "write the casks due as JSON")
	path, err := oneFile(fs, args)
	if err != nil {
		return err
	}
	on, err := onDate(*onText)
	if err != nil {
		return err
	}
	every, err := units.Positive(*everyText, units.Duration)
	if err != nil {
		return usagef("--every: %v", err)
	}
	draw, err := units.Positive(*drawText, units.Volume)
	if err != nil {
		return usagef("--draw: %v", err)
	}
	f, sys, err := loadWarehouse(path, *override)
	if err != nil {
		return err
	}
	due := stock.Due(f, on, every)
	alcohol := 0.0
	type row struct {
		ID   string  `json:"id"`
		Last string  `json:"last_sampled"`
		Days float64 `json:"days_since"`
		At   string  `json:"place"`
	}
	rows := make([]row, 0, len(due))
	for _, c := range due {
		est, err := stock.Of(f, c, on)
		if err != nil {
			return err
		}
		alcohol += draw * est.Strength
		last := c.LastSampled(on)
		when := last.Format(warehouse.DateLayout)
		if last.Equal(c.Filled) {
			when = "never"
		}
		rows = append(rows, row{ID: c.ID, Last: when, Days: round(on.Sub(last).Hours()/24, 0), At: c.At.String()})
	}
	if *asJSON {
		return writeJSON(e, map[string]any{"due": rows, "draw_l": round(draw*float64(len(due)), 3),
			"alcohol_lpa": round(alcohol, 3)})
	}
	if len(due) == 0 {
		fmt.Fprintf(e.stdout, "every cask has been sampled within %s\n", units.Age(every))
		return nil
	}
	t := newTable(e.stdout, "cask", "last sampled", "since", "place")
	for _, r := range rows {
		t.row(r.ID, r.Last, units.Age(r.Days), r.At)
	}
	t.flush()
	fmt.Fprintf(e.stdout, "\n%d casks due; a round of %s each takes %s, %s litres of pure alcohol\n", len(due),
		sys.Show(draw, units.Volume, 2), sys.Show(draw*float64(len(due)), units.Volume, 2), number(alcohol, 2))
	return nil
}
