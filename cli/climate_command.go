package cli

import (
	"fmt"
	"os"
	"time"

	"github.com/craftbyte-dev/crozeworks/cask"
	"github.com/craftbyte-dev/crozeworks/climate"
	"github.com/craftbyte-dev/crozeworks/mature"
	"github.com/craftbyte-dev/crozeworks/strength"
	"github.com/craftbyte-dev/crozeworks/units"
)

func init() {
	register("climate", command{
		summary: "a warehouse climate month by month, each floor's range, and what a barrel loses there a year",
		usage:   "crozeworks climate [--climate C | --log FILE.csv] [--store S] [--floors N] [--json]",
		run:     runClimate,
	})
	examples["climate"] = "crozeworks climate --log examples/kilnbrae-logger.csv --store dunnage"
}

func runClimate(e env, args []string) error {
	fs := flags("climate")
	override := unitsFlag(fs)
	name := fs.String("climate", "speyside", "a built in climate")
	logPath := fs.String("log", "", "a logger's CSV of time, temperature and humidity, instead of a built in climate")
	storeName := fs.String("store", "dunnage", "the kind of warehouse")
	floors := fs.Int("floors", 0, "floors to show (the store's usual)")
	asJSON := fs.Bool("json", false, "write the climate as JSON")
	if err := noFiles(fs, args); err != nil {
		return err
	}
	sys, err := system(*override, units.Metric)
	if err != nil {
		return err
	}
	store, err := climate.StoreNamed(*storeName)
	if err != nil {
		return usagef("--store: %v", err)
	}
	var y climate.Year
	if *logPath != "" {
		raw, err := os.Open(*logPath)
		if err != nil {
			return fmt.Errorf("could not read %s: %w", *logPath, err)
		}
		defer raw.Close()
		lg, err := climate.ReadLog(raw)
		if err != nil {
			return fmt.Errorf("%s: %w", *logPath, err)
		}
		if y, err = lg.Year("logged"); err != nil {
			return fmt.Errorf("%s: %w", *logPath, err)
		}
	} else if y, err = climate.Named(*name); err != nil {
		return usagef("--climate: %v", err)
	}
	n := *floors
	if n == 0 {
		n = store.Floors
	}
	if n < 1 || n > 12 {
		return usagef("--floors: 1 to 12")
	}
	barrel, _ := cask.Named("barrel")
	type floorRow struct {
		Floor    int     `json:"floor"`
		LowC     float64 `json:"coldest_c"`
		HighC    float64 `json:"warmest_c"`
		Loss     float64 `json:"loss"`
		Strength float64 `json:"strength_change"`
	}
	var rows []floorRow
	for fl := 0; fl < n; fl++ {
		lo, hi := store.Range(y, fl)
		p := mature.Place{Year: y, Store: store, Floor: fl, Start: 59}
		states, err := mature.Evaporate(mature.From(barrel.Cask, barrel.Stave, 2), strength.FromStrength(barrel.Volume()*0.99, 0.635),
			p.Air(), mature.DefaultRates, 365, 365)
		if err != nil {
			return err
		}
		last := states[len(states)-1]
		rows = append(rows, floorRow{Floor: fl, LowC: round(lo, 1), HighC: round(hi, 1),
			Loss: round(1-last.Volume()/states[0].Volume(), 4), Strength: round(last.Strength()-0.635, 4)})
	}
	if *asJSON {
		months := make([]map[string]float64, 12)
		for m := 0; m < 12; m++ {
			months[m] = map[string]float64{"temp_c": round(y.Temp[m], 2), "humidity": round(y.Humidity[m], 3)}
		}
		return writeJSON(e, map[string]any{"climate": y.Name, "store": store.Name, "months": months, "floors": rows})
	}
	fmt.Fprintf(e.stdout, "%s air around a %s store, a mean of %s and %s%% humidity\n", y.Name, store.Name,
		sys.Show(y.Mean(), units.Temperature, 1), number(y.MeanHumidity()*100, 0))
	t := newTable(e.stdout, "month", "air", "humidity")
	for m := 0; m < 12; m++ {
		t.row(time.Month(m + 1).String()[:3], sys.Show(y.Temp[m], units.Temperature, 1), number(y.Humidity[m]*100, 0)+"%")
	}
	t.flush()
	fmt.Fprintln(e.stdout, "\na refill barrel of new make at 63.5% filled in March, after a year:")
	t = newTable(e.stdout, "floor", "coldest", "warmest", "loses", "strength")
	for _, r := range rows {
		t.row(fmt.Sprint(r.Floor), sys.Show(r.LowC, units.Temperature, 1), sys.Show(r.HighC, units.Temperature, 1),
			number(r.Loss*100, 1)+"%", signed(r.Strength*100, 2)+" points")
	}
	t.flush()
	return nil
}
