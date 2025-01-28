package cli

import (
	"fmt"

	"github.com/craftbyte-dev/crozeworks/cask"
	"github.com/craftbyte-dev/crozeworks/units"
)

func init() {
	register("catalogue", command{
		summary: "the standard cask sizes, their inside measures and what they hold",
		usage:   "crozeworks catalogue [--units si|us|imperial] [--json]",
		run:     runCatalogue,
	})
	examples["catalogue"] = "crozeworks catalogue --units us"
}

func runCatalogue(e env, args []string) error {
	fs := flags("catalogue")
	override := unitsFlag(fs)
	asJSON := fs.Bool("json", false, "write the catalogue as JSON, in litres and millimetres")
	if err := noFiles(fs, args); err != nil {
		return err
	}
	sys, err := system(*override, units.Metric)
	if err != nil {
		return err
	}
	list := cask.Catalogue()
	if *asJSON {
		type row struct {
			Name    string   `json:"name"`
			Aliases []string `json:"aliases,omitempty"`
			Nominal float64  `json:"nominal_l"`
			Volume  float64  `json:"volume_l"`
			Length  float64  `json:"length_mm"`
			Bilge   float64  `json:"bilge_mm"`
			Head    float64  `json:"head_mm"`
			Stave   float64  `json:"stave_mm"`
			Surface float64  `json:"surface_cm2_per_l"`
			Tare    float64  `json:"tare_kg"`
			Wood    string   `json:"wood"`
			Use     string   `json:"use"`
		}
		rows := make([]row, len(list))
		for i, c := range list {
			rows[i] = row{Name: c.Name, Aliases: c.Aliases, Nominal: c.Nominal, Volume: round(c.Volume(), 1),
				Length: round(c.Length*1000, 0), Bilge: round(c.Bilge*1000, 0), Head: round(c.Head*1000, 0),
				Stave: round(c.Stave*1000, 0), Surface: round(c.SurfaceRatio(), 1), Tare: c.Tare,
				Wood: c.Wood, Use: c.Use}
		}
		return writeJSON(e, rows)
	}
	t := newTable(e.stdout, "cask", "holds", "length", "bilge", "head", "cm2/l", "empty", "oak")
	for _, c := range list {
		t.row(c.Name, sys.Write(c.Volume(), units.Volume), sys.Write(c.Length, units.Length),
			sys.Write(c.Bilge, units.Length), sys.Write(c.Head, units.Length), number(c.SurfaceRatio(), 0),
			sys.Show(c.Tare, units.Mass, 0), c.Wood)
	}
	t.flush()
	fmt.Fprintln(e.stdout, "\nmeasures are inside; cm2/l is the oak each litre touches")
	return nil
}
