package cli

import (
	"fmt"

	"github.com/craftbyte-dev/crozeworks/cask"
	"github.com/craftbyte-dev/crozeworks/units"
)

func init() {
	register("gauge", command{
		summary: "a cask's volume by each gauging variety, its mean diameter and surface",
		usage:   "crozeworks gauge (--cask NAME | --length L --bilge D --head d [--outside ...]) [--shape S] [--json] [--svg FILE]",
		run:     runGauge,
	})
	examples["gauge"] = "crozeworks gauge --length 830mm --bilge 580mm --head 500mm"
}

func runGauge(e env, args []string) error {
	fs := flags("gauge")
	spec := caskFlags(fs)
	override := unitsFlag(fs)
	asJSON := fs.Bool("json", false, "write the result as JSON, in litres and millimetres")
	svgPath := fs.String("svg", "", "also draw the cask in section into this SVG file")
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
	if *svgPath != "" {
		if err := drawCask(spec, c, -1, *svgPath); err != nil {
			return err
		}
	}
	if *asJSON {
		by := map[string]float64{}
		for _, s := range cask.Shapes() {
			v := c
			v.Shape = s
			by[s.String()] = round(v.Volume(), 2)
		}
		return writeJSON(e, map[string]any{
			"length_mm": round(c.Length*1000, 1), "bilge_mm": round(c.Bilge*1000, 1),
			"head_mm": round(c.Head*1000, 1), "shape": c.Shape.String(), "volume_l": round(c.Volume(), 2),
			"by_shape_l": by, "mean_diameter_mm": round(c.MeanDiameter()*1000, 1),
			"mean_factor": round(c.MeanFactor(), 3), "surface_m2": round(c.Surface(), 3),
			"surface_cm2_per_l": round(c.SurfaceRatio(), 1),
		})
	}
	fmt.Fprintf(e.stdout, "%s: %s long inside, %s at the bilge, %s at the heads\n", c.Name,
		sys.Write(c.Length, units.Length), sys.Write(c.Bilge, units.Length), sys.Write(c.Head, units.Length))
	fmt.Fprintf(e.stdout, "  holds %s as %s %s\n", sys.Write(c.Volume(), units.Volume), article(c.Shape), c.Shape)
	fmt.Fprintf(e.stdout, "  mean diameter %s, %s of the way from head to bilge\n",
		sys.Show(c.MeanDiameter(), units.Length, sys.LengthDecimals+1), number(c.MeanFactor(), 3))
	fmt.Fprintf(e.stdout, "  wetted surface %s, %s cm2 for each litre\n\n", sys.Show(c.Surface(), units.Area, 2),
		number(c.SurfaceRatio(), 1))
	t := newTable(e.stdout, "if it is", "it holds", "")
	for _, s := range cask.Shapes() {
		v := c
		v.Shape = s
		mark := ""
		if s == c.Shape {
			mark = "<"
		}
		t.row(s.String(), sys.Write(v.Volume(), units.Volume), mark)
	}
	t.flush()
	return nil
}

func article(s cask.Shape) string {
	if s == cask.Arc {
		return "an"
	}
	return "a"
}
