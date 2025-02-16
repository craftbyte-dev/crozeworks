package cli

import (
	"fmt"

	"github.com/craftbyte-dev/crozeworks/hoop"
	"github.com/craftbyte-dev/crozeworks/units"
)

// SteelDensity is the density of hoop iron, kg/m3.
const SteelDensity = 7850

func init() {
	register("hoops", command{
		summary: "the hoops for a cask: where they sit, the iron to cut, and how far to drive them",
		usage:   "crozeworks hoops CASK [--ends E] [--width W] [--iron T] [--overlap O] [--drive D] [--dry S] [--json]",
		run:     runHoops,
	})
	examples["hoops"] = "crozeworks hoops --cask barrel --dry 0.8"
}

func runHoops(e env, args []string) error {
	fs := flags("hoops")
	spec := caskFlags(fs)
	override := unitsFlag(fs)
	endsText := fs.String("ends", "30 mm", "how far the staves run past each head")
	widthText := fs.String("width", "38 mm", "the width of the hoop iron (bilge hoops a quarter wider)")
	ironText := fs.String("iron", "1.8 mm", "the thickness of the hoop iron")
	overlapText := fs.String("overlap", "50 mm", "the overlap left for the rivets")
	driveText := fs.String("drive", "15 mm", "how far each hoop is driven home from where it starts")
	dry := fs.Float64("dry", 0, "percent the staves have shrunk across, to re-drive the hoops of a dry cask")
	asJSON := fs.Bool("json", false, "write the hoops as JSON, in millimetres")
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
	var ends, width, iron, overlap, drive float64
	for _, m := range []struct {
		text string
		into *float64
		name string
	}{{*endsText, &ends, "--ends"}, {*widthText, &width, "--width"}, {*ironText, &iron, "--iron"},
		{*overlapText, &overlap, "--overlap"}, {*driveText, &drive, "--drive"}} {
		v, err := units.Parse(m.text, units.Length)
		if err != nil || v < 0 {
			return usagef("%s: give a length of zero or more", m.name)
		}
		*m.into = v
	}
	set, err := hoop.Set(c, staveT, hoop.Standard(c, ends, width, iron), overlap)
	if err != nil {
		return err
	}
	makes := make([]float64, len(set))
	redrive := make([]float64, len(set))
	mass := 0.0
	for i, h := range set {
		if makes[i], err = hoop.MakeFor(c, staveT, ends, h.At, drive); err != nil {
			return err
		}
		if *dry != 0 {
			if redrive[i], err = hoop.Shrink(c, staveT, h.At, *dry/100); err != nil {
				return fmt.Errorf("the %s hoops: %w", h.Name, err)
			}
		}
		mass += 2 * h.Length * h.Width * h.Thickness * SteelDensity
	}
	from := func(at float64) float64 { return c.Length/2 + ends - at }
	if *asJSON {
		rows := make([]map[string]any, len(set))
		for i, h := range set {
			row := map[string]any{"name": h.Name, "from_end_mm": round(from(h.At)*1000, 1),
				"seated_mm": round(h.Inner*1000, 1), "make_to_mm": round(makes[i]*1000, 1),
				"flare_mm": round(h.Flare*1000, 1), "iron_mm": round(h.Length*1000, 0)}
			if *dry != 0 {
				row["redrive_mm"] = round(redrive[i]*1000, 1)
			}
			rows[i] = row
		}
		return writeJSON(e, map[string]any{"cask": c.Name, "hoops": rows,
			"iron_total_mm": round(hoop.Total(set)*1000, 0), "iron_kg": round(mass, 2)})
	}
	fmt.Fprintf(e.stdout, "%s: six hoops of %s iron, %s of it weighing %s\n", c.Name,
		sys.Show(iron, units.Length, sys.LengthDecimals+1), sys.Write(hoop.Total(set), units.Length),
		sys.Show(mass, units.Mass, 1))
	header := []string{"pair", "from end", "seated", "make to", "flare", "cut"}
	if *dry != 0 {
		header = append(header, "drive again")
	}
	t := newTable(e.stdout, header...)
	for i, h := range set {
		cells := []string{h.Name, sys.Write(from(h.At), units.Length), sys.Show(h.Inner, units.Length, sys.LengthDecimals+1),
			sys.Show(makes[i], units.Length, sys.LengthDecimals+1), sys.Show(h.Flare, units.Length, sys.LengthDecimals+1),
			sys.Write(h.Length, units.Length)}
		if *dry != 0 {
			cells = append(cells, sys.Show(redrive[i], units.Length, sys.LengthDecimals+1))
		}
		t.row(cells...)
	}
	t.flush()
	fmt.Fprintln(e.stdout, "\ntruss in this order:")
	for i, step := range hoop.Order(hoop.Standard(c, ends, width, iron)) {
		fmt.Fprintf(e.stdout, "  %d. %s\n", i+1, step)
	}
	return nil
}
