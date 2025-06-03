package cli

import (
	"fmt"

	"github.com/craftbyte-dev/crozeworks/mature"
	"github.com/craftbyte-dev/crozeworks/strength"
	"github.com/craftbyte-dev/crozeworks/units"
)

func init() {
	register("sensitivity", command{
		summary: "how a year's loss and strength change with steady temperature and humidity",
		usage:   "crozeworks sensitivity CASK [--strength S] [--temps LIST] [--humidity LIST] [--json]",
		run:     runSensitivity,
	})
	examples["sensitivity"] = `crozeworks sensitivity --cask barrel --temps "5,10,15,20,25,30 C" --humidity 50,60,70,80,90`
}

func runSensitivity(e env, args []string) error {
	fs := flags("sensitivity")
	spec := caskFlags(fs)
	override := unitsFlag(fs)
	strText := fs.String("strength", "63.5%", "the strength filled at")
	tempsText := fs.String("temps", "5,10,15,20,25,30 C", "the temperatures")
	humText := fs.String("humidity", "50,60,70,80,90", "the humidities, in percent")
	asJSON := fs.Bool("json", false, "write the grid as JSON")
	if err := noFiles(fs, args); err != nil {
		return err
	}
	sys, err := system(*override, units.Metric)
	if err != nil {
		return err
	}
	c, err := spec.resolve()
	if err != nil {
		return err
	}
	staveT, err := spec.thickness()
	if err != nil {
		return err
	}
	abv, err := strength.Parse(*strText)
	if err != nil {
		return usagef("--strength: %v", err)
	}
	temps, err := parseTemps(*tempsText)
	if err != nil {
		return usagef("--temps: %v", err)
	}
	var hums []float64
	for _, p := range splitTrim(*humText) {
		v, err := fraction(p + "%")
		if err != nil || v <= 0 || v >= 1 {
			return usagef("--humidity: %q is not a humidity between 0 and 100", p)
		}
		hums = append(hums, v)
	}
	m := mature.From(c, staveT, 2)
	grid, err := mature.Grid(m, abv, temps, hums)
	if err != nil {
		return err
	}
	if *asJSON {
		var cells []map[string]float64
		for _, row := range grid {
			for _, cl := range row {
				cells = append(cells, map[string]float64{"temp_c": cl.Temp, "humidity": cl.Humidity,
					"loss": round(cl.Loss, 4), "strength_change": round(cl.Change, 4)})
			}
		}
		return writeJSON(e, map[string]any{"cask": c.Name, "strength": abv, "cells": cells})
	}
	header := []string{"air"}
	for _, h := range hums {
		header = append(header, number(h*100, 0)+"%")
	}
	fmt.Fprintf(e.stdout, "a year in a refill %s of spirit at %s, in steady air\n\nshare of the volume lost:\n",
		c.Name, strength.Percent(abv))
	t := newTable(e.stdout, header...)
	for i, row := range grid {
		cells := []string{sys.Show(temps[i], units.Temperature, 0)}
		for _, cl := range row {
			cells = append(cells, number(cl.Loss*100, 1)+"%")
		}
		t.row(cells...)
	}
	t.flush()
	fmt.Fprintln(e.stdout, "\nchange in strength, points:")
	t = newTable(e.stdout, header...)
	for i, row := range grid {
		cells := []string{sys.Show(temps[i], units.Temperature, 0)}
		for _, cl := range row {
			cells = append(cells, signed(cl.Change*100, 2))
		}
		t.row(cells...)
	}
	t.flush()
	for _, temp := range []float64{10, 20} {
		if h, err := mature.Balance(m, abv, temp); err == nil {
			fmt.Fprintf(e.stdout, "\nat %s the strength holds at %s%% humidity; drier air raises it", sys.Show(temp, units.Temperature, 0),
				number(h*100, 0))
		}
	}
	fmt.Fprintln(e.stdout)
	return nil
}
