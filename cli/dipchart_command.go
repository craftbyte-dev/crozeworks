package cli

import (
	"encoding/csv"
	"fmt"
	"strconv"

	"github.com/craftbyte-dev/crozeworks/gauge"
	"github.com/craftbyte-dev/crozeworks/svg"
	"github.com/craftbyte-dev/crozeworks/units"
)

func init() {
	register("dipchart", command{
		summary: "a dip chart for a cask: contents for each depth, or the depth for each volume",
		usage:   "crozeworks dipchart CASK [--position side|head] (--step D | --every V) [--csv | --json] [--svg FILE]",
		run:     runDipchart,
	})
	examples["dipchart"] = "crozeworks dipchart --cask barrel --step 20mm"
}

func runDipchart(e env, args []string) error {
	fs := flags("dipchart")
	spec := caskFlags(fs)
	override := unitsFlag(fs)
	posText := fs.String("position", "side", "side (bung up) or head (standing)")
	stepText := fs.String("step", "", "a line for every step of dip, such as 10 mm")
	everyText := fs.String("every", "", "a line for every volume, such as 5 l")
	asCSV := fs.Bool("csv", false, "write the chart as CSV, in the chosen units without names")
	asJSON := fs.Bool("json", false, "write the chart as JSON, in millimetres and litres")
	svgPath := fs.String("svg", "", "also draw the chart into this SVG file")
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
	pos, err := gauge.PositionNamed(*posText)
	if err != nil {
		return usagef("--position: %v", err)
	}
	if *asCSV && *asJSON {
		return usagef("give --csv or --json, not both")
	}
	var lines []gauge.Line
	switch {
	case *stepText != "" && *everyText != "":
		return usagef("give --step or --every, not both")
	case *everyText != "":
		every, err := units.Positive(*everyText, units.Volume)
		if err != nil {
			return usagef("--every: %v", err)
		}
		if lines, err = gauge.ByVolume(c, pos, every); err != nil {
			return err
		}
	default:
		step := 0.01
		if sys.Length == "in" {
			step = units.Inch / 2
		}
		if *stepText != "" {
			if step, err = units.Positive(*stepText, units.Length); err != nil {
				return usagef("--step: %v", err)
			}
		}
		if lines, err = gauge.ByDepth(c, pos, step); err != nil {
			return err
		}
	}
	if *svgPath != "" {
		wet := make([]float64, len(lines))
		vol := make([]float64, len(lines))
		for i, l := range lines {
			wet[i] = units.In(l.Wet, units.Length, sys.Length)
			vol[i] = units.In(l.Contents, units.Volume, sys.Volume)
		}
		title := fmt.Sprintf("dip chart: %s %s", c.Name, pos)
		if err := writeFile(*svgPath, svg.DipChart(title, wet, vol, sys.Length, sys.Volume)); err != nil {
			return err
		}
	}
	switch {
	case *asJSON:
		type row struct {
			Wet      float64 `json:"wet_mm"`
			Contents float64 `json:"contents_l"`
		}
		rows := make([]row, len(lines))
		for i, l := range lines {
			rows[i] = row{Wet: round(l.Wet*1000, 1), Contents: round(l.Contents, 2)}
		}
		return writeJSON(e, map[string]any{"cask": c.Name, "position": pos.String(), "lines": rows})
	case *asCSV:
		w := csv.NewWriter(e.stdout)
		_ = w.Write([]string{"wet_" + sys.Length, "contents_" + sys.Volume})
		for _, l := range lines {
			_ = w.Write([]string{
				strconv.FormatFloat(units.In(l.Wet, units.Length, sys.Length), 'f', sys.LengthDecimals+1, 64),
				strconv.FormatFloat(units.In(l.Contents, units.Volume, sys.Volume), 'f', sys.VolumeDecimals, 64),
			})
		}
		w.Flush()
		return w.Error()
	}
	fmt.Fprintf(e.stdout, "dip chart for %s %s, %s in all\n", c.Name, pos, sys.Write(c.Volume(), units.Volume))
	t := newTable(e.stdout, "wet dip", "holds", "full")
	for _, l := range lines {
		t.row(sys.Show(l.Wet, units.Length, sys.LengthDecimals+1), sys.Write(l.Contents, units.Volume),
			number(l.Contents/c.Volume()*100, 1)+"%")
	}
	t.flush()
	return nil
}
