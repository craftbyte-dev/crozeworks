package cli

import (
	"fmt"

	"github.com/craftbyte-dev/crozeworks/stock"
	"github.com/craftbyte-dev/crozeworks/svg"
	"github.com/craftbyte-dev/crozeworks/units"
	"github.com/craftbyte-dev/crozeworks/warehouse"
)

func init() {
	register("forecast", command{
		summary: "the warehouse's stock year by year from a date, and what the angels take of it",
		usage:   "crozeworks forecast [--years Y] [--on DATE] [--svg FILE] [--json] WAREHOUSE.json",
		run:     runForecast,
	})
	examples["forecast"] = "crozeworks forecast --years 8 --on 2025-03-01 examples/kilnbrae.json"
}

func runForecast(e env, args []string) error {
	fs := flags("forecast")
	override := unitsFlag(fs)
	onText := onFlag(fs)
	years := fs.Int("years", 10, "how many years ahead")
	svgPath := fs.String("svg", "", "also draw the forecast into this SVG file")
	asJSON := fs.Bool("json", false, "write the forecast as JSON")
	path, err := oneFile(fs, args)
	if err != nil {
		return err
	}
	on, err := onDate(*onText)
	if err != nil {
		return err
	}
	if *years < 1 || *years > 50 {
		return usagef("--years: forecast 1 to 50 years")
	}
	f, sys, err := loadWarehouse(path, *override)
	if err != nil {
		return err
	}
	points, err := stock.Forecast(f, on, *years)
	if err != nil {
		return err
	}
	if *svgPath != "" {
		var xs, vol, lpa []float64
		for _, p := range points {
			xs = append(xs, float64(p.Date.Year())+float64(p.Date.YearDay()-1)/365.25)
			vol = append(vol, units.In(p.Volume, units.Volume, sys.Volume))
			lpa = append(lpa, p.Alcohol)
		}
		doc := svg.Panels(f.Name+": stock in bond", "year", []svg.Panel{
			{YLabel: "volume, " + sys.Volume, Series: []svg.Series{{Name: "volume", X: xs, Y: vol}}},
			{YLabel: "litres of pure alcohol", Series: []svg.Series{{Name: "alcohol", X: xs, Y: lpa}}},
		})
		if err := writeFile(*svgPath, doc); err != nil {
			return err
		}
	}
	if *asJSON {
		rows := make([]map[string]any, len(points))
		for i, p := range points {
			rows[i] = map[string]any{"date": p.Date.Format(warehouse.DateLayout), "casks": p.Casks,
				"volume_l": round(p.Volume, 1), "alcohol_lpa": round(p.Alcohol, 1), "lost_l": round(p.Lost, 1),
				"lost_lpa": round(p.LostAlcohol, 1)}
		}
		return writeJSON(e, map[string]any{"warehouse": f.Name, "share_lost": round(stock.Share(points), 4), "years": rows})
	}
	fmt.Fprintf(e.stdout, "%s from %s, with nothing bottled or added\n", f.Name, on.Format("2 January 2006"))
	t := newTable(e.stdout, "date", "casks", "volume", "alcohol", "angels took", "of alcohol")
	for _, p := range points {
		t.row(p.Date.Format(warehouse.DateLayout), fmt.Sprint(p.Casks), sys.Write(p.Volume, units.Volume),
			number(p.Alcohol, 1)+" lpa", sys.Write(p.Lost, units.Volume), number(p.LostAlcohol, 1)+" lpa")
	}
	t.flush()
	fmt.Fprintf(e.stdout, "\nthe angels take %s%% of today's alcohol over %d years\n", number(stock.Share(points)*100, 1), *years)
	return nil
}
