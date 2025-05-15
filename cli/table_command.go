package cli

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/crozeworks/blend"
	"github.com/craftbyte-dev/crozeworks/strength"
	"github.com/craftbyte-dev/crozeworks/units"
)

func init() {
	register("table", command{
		summary: "a gauger's card: true strengths for readings, densities, or the water to reduce each strength",
		usage:   "crozeworks table [--of correction|density|water] [--from S] [--to S] [--step P] [--temps LIST] [--down-to LIST] [--csv] [--json]",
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
	of := fs.String("of", "correction", "correction, density or water")
	downText := fs.String("down-to", "40%, 43%, 46%", "for --of water: the strengths to reduce to")
	if err := noFiles(fs, args); err != nil {
		return err
	}
	if *of != "correction" && *of != "density" && *of != "water" {
		return usagef("--of: correction, density or water, not %q", *of)
	}
	if *asCSV && *asJSON {
		return usagef("give --csv or --json, not both")
	}
	rs, err := readings(*fromText, *toText, *step)
	if err != nil {
		return err
	}
	if *of != "correction" {
		return otherTable(e, *of, rs, *tempsText, *downText, *asCSV, *asJSON)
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

// otherTable prints the density card or the reduction card: a row for each strength, a
// column for each temperature or target strength.
func otherTable(e env, of string, rs []float64, tempsText, downText string, asCSV, asJSON bool) error {
	var cols []float64
	var header []string
	var cell func(abv, col float64) (float64, bool)
	var note string
	switch of {
	case "density":
		temps, err := parseTemps(tempsText)
		if err != nil {
			return usagef("--temps: %v", err)
		}
		cols, header = temps, []string{"strength"}
		for _, t := range temps {
			header = append(header, number(t, 1)+" C")
		}
		cell = func(abv, t float64) (float64, bool) { return strength.Density(abv, t), true }
		note = "density, kg/m3"
	default:
		for _, p := range splitTrim(downText) {
			v, err := strength.Parse(p)
			if err != nil {
				return usagef("--down-to: %v", err)
			}
			cols = append(cols, v)
		}
		header = []string{"strength"}
		for _, c := range cols {
			header = append(header, "to "+strength.Percent(c))
		}
		cell = func(abv, to float64) (float64, bool) {
			if to > abv {
				return 0, false
			}
			w, _, err := blend.Water(100, abv, to)
			return w, err == nil
		}
		note = "litres of water to add to 100 litres"
	}
	if asJSON {
		out := make([]map[string]any, len(rs))
		for i, r := range rs {
			cells := map[string]any{}
			for j, c := range cols {
				if v, ok := cell(r, c); ok {
					cells[header[j+1]] = round(v, 3)
				}
			}
			out[i] = map[string]any{"strength": round(r, 4), "cells": cells}
		}
		return writeJSON(e, out)
	}
	if asCSV {
		fmt.Fprintln(e.stdout, joinCSV(header))
	}
	t := newTable(e.stdout, header...)
	for _, r := range rs {
		cells := []string{strength.Percent(r)}
		if asCSV {
			cells[0] = number(r*100, 2)
		}
		for _, c := range cols {
			if v, ok := cell(r, c); ok {
				cells = append(cells, number(v, 2))
			} else {
				cells = append(cells, "")
			}
		}
		if asCSV {
			fmt.Fprintln(e.stdout, joinCSV(cells))
		} else {
			t.row(cells...)
		}
	}
	if !asCSV {
		t.flush()
		fmt.Fprintln(e.stdout, "\n"+note)
	}
	return nil
}
