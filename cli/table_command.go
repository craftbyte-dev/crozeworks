package cli

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/crozeworks/strength"
	"github.com/craftbyte-dev/crozeworks/units"
)

func init() {
	register("table", command{
		summary: "a gauger's card: the true strength for each alcoholometer reading at each temperature",
		usage:   "crozeworks table [--from S] [--to S] [--step P] [--temps LIST] [--csv] [--json]",
		run:     runTable,
	})
	examples["table"] = `crozeworks table --from 55% --to 70% --step 2.5 --temps "5,10,15,20,25 C"`
}

// readings lists strengths from one to another by a step of points.
func readings(fromText, toText string, step float64) ([]float64, error) {
	from, err := strength.Parse(fromText)
	if err != nil {
		return nil, usagef("--from: %v", err)
	}
	to, err := strength.Parse(toText)
	if err != nil {
		return nil, usagef("--to: %v", err)
	}
	if !(step > 0) || to < from || (to-from)/(step/100) > 200 {
		return nil, usagef("--step: give a step of points that makes up to 200 lines from --from to --to")
	}
	var out []float64
	for v := from; v <= to+1e-9; v += step / 100 {
		out = append(out, math.Round(v*1e6)/1e6)
	}
	return out, nil
}

func runTable(e env, args []string) error {
	fs := flags("table")
	fromText := fs.String("from", "40%", "the lowest reading")
	toText := fs.String("to", "70%", "the highest reading")
	step := fs.Float64("step", 5, "points between readings")
	tempsText := fs.String("temps", "5,10,15,20,25,30 C", "the temperatures, split by commas with a unit")
	asCSV := fs.Bool("csv", false, "write the card as CSV")
	asJSON := fs.Bool("json", false, "write the card as JSON")
	if err := noFiles(fs, args); err != nil {
		return err
	}
	if *asCSV && *asJSON {
		return usagef("give --csv or --json, not both")
	}
	rs, err := readings(*fromText, *toText, *step)
	if err != nil {
		return err
	}
	temps, err := parseTemps(*tempsText)
	if err != nil {
		return usagef("--temps: %v", err)
	}
	rows, err := strength.Table(rs, temps)
	if err != nil {
		return err
	}
	header := []string{"reading"}
	for _, t := range temps {
		header = append(header, number(t, 1)+" C")
	}
	switch {
	case *asJSON:
		out := make([]map[string]any, len(rows))
		for i, r := range rows {
			cells := map[string]float64{}
			for j, t := range temps {
				cells[number(t, 1)] = round(r.True[j], 4)
			}
			out[i] = map[string]any{"reading": round(r.Apparent, 4), "true_by_c": cells}
		}
		return writeJSON(e, out)
	case *asCSV:
		fmt.Fprintln(e.stdout, joinCSV(header))
		for _, r := range rows {
			cells := []string{number(r.Apparent*100, 2)}
			for _, v := range r.True {
				cells = append(cells, number(v*100, 2))
			}
			fmt.Fprintln(e.stdout, joinCSV(cells))
		}
		return nil
	}
	t := newTable(e.stdout, header...)
	for _, r := range rows {
		cells := []string{strength.Percent(r.Apparent)}
		for _, v := range r.True {
			cells = append(cells, number(v*100, 1))
		}
		t.row(cells...)
	}
	t.flush()
	fmt.Fprintln(e.stdout, "\ntrue strength at 20 C, percent by volume")
	return nil
}

// parseTemps reads temperatures split by commas with one unit at the end: "5,10,15 C".
func parseTemps(text string) ([]float64, error) {
	var out []float64
	parts := splitTrim(text)
	unit := "C"
	last := parts[len(parts)-1]
	for i := len(last) - 1; i >= 0; i-- {
		if (last[i] >= '0' && last[i] <= '9') || last[i] == '.' {
			unit = last[i+1:]
			break
		}
	}
	for i, p := range parts {
		if i == len(parts)-1 {
			p = p[:len(p)-len(unit)]
		}
		v, err := units.Parse(p+" "+unit, units.Temperature)
		if err != nil {
			return nil, err
		}
		if err := strength.CheckTemperature(v); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}
