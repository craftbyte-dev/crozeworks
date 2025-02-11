package cli

import (
	"fmt"

	"github.com/craftbyte-dev/crozeworks/head"
	"github.com/craftbyte-dev/crozeworks/units"
)

func init() {
	register("head", command{
		summary: "the boards, dowels and bevel of a cask's head, and the divider setting to strike it",
		usage:   "crozeworks head CASK [--croze-depth D] [--head-thickness T] [--boards N] [--middle M] [--json]",
		run:     runHead,
	})
	examples["head"] = "crozeworks head --cask hogshead --boards 5"
}

func runHead(e env, args []string) error {
	fs := flags("head")
	spec := caskFlags(fs)
	override := unitsFlag(fs)
	depthText := fs.String("croze-depth", "4 mm", "how deep the croze is cut into the staves")
	boards := fs.Int("boards", 4, "how many boards the head is made from")
	middle := fs.Float64("middle", 1.3, "how much wider the middle board is than the rest")
	edgeText := fs.String("edge", "6 mm", "the thickness left at the rim to go into the croze")
	bevelText := fs.String("bevel-width", "45 mm", "how far in from the rim the bevel runs")
	asJSON := fs.Bool("json", false, "write the plan as JSON, in millimetres")
	if err := noFiles(fs, args); err != nil {
		return err
	}
	sys, err := system(*override, units.Metric)
	if err != nil {
		return err
	}
	if *spec.outside {
		return usagef("the head command takes inside measures; --head-thickness here is the head's own")
	}
	c, err := spec.resolve()
	if err != nil {
		return err
	}
	thick, err := spec.thickness()
	if err != nil {
		return err
	}
	if *spec.headT != "" {
		if thick, err = units.Positive(*spec.headT, units.Length); err != nil {
			return usagef("--head-thickness: %v", err)
		}
	}
	lengths := map[string]*float64{}
	var depth, edge, bevelWidth float64
	lengths["--croze-depth"], lengths["--edge"], lengths["--bevel-width"] = &depth, &edge, &bevelWidth
	for name, text := range map[string]string{"--croze-depth": *depthText, "--edge": *edgeText, "--bevel-width": *bevelText} {
		v, err := units.Parse(text, units.Length)
		if err != nil || v < 0 {
			return usagef("%s: give a length of zero or more", name)
		}
		*lengths[name] = v
	}
	p, err := head.Make(head.Croze(c.Head, depth), thick, *boards, *middle)
	if err != nil {
		return err
	}
	bevel, err := head.Bevel(thick, edge, bevelWidth)
	if err != nil {
		return err
	}
	if *asJSON {
		rows := make([]map[string]float64, len(p.Boards))
		for i, b := range p.Boards {
			rows[i] = map[string]float64{"width_mm": round(b.Width*1000, 1), "length_mm": round(b.Length*1000, 1),
				"area_m2": round(b.Area, 4)}
		}
		return writeJSON(e, map[string]any{"cask": c.Name, "diameter_mm": round(p.Diameter*1000, 1),
			"thickness_mm": round(thick*1000, 1), "divider_mm": round(head.Divider(p.Diameter)*1000, 1),
			"bevel_deg": round(bevel, 2), "dowels": len(p.Dowels), "oak_m3": round(p.Oak(), 5), "boards": rows})
	}
	fmt.Fprintf(e.stdout, "%s head: %s across in the croze, %s thick\n", c.Name,
		sys.Show(p.Diameter, units.Length, sys.LengthDecimals+1), sys.Show(thick, units.Length, sys.LengthDecimals+1))
	fmt.Fprintf(e.stdout, "  set the dividers to %s and step six times round the croze to strike it\n",
		sys.Show(head.Divider(p.Diameter), units.Length, sys.LengthDecimals+1))
	fmt.Fprintf(e.stdout, "  bevel the rim %s degrees each side, leaving %s at the edge\n", number(bevel, 1),
		sys.Show(edge, units.Length, sys.LengthDecimals+1))
	fmt.Fprintf(e.stdout, "  %d dowels, two in each joint; %s litres of oak a head\n\n", len(p.Dowels),
		number(p.Oak()*1000, 2))
	t := newTable(e.stdout, "board", "width", "cut to", "area")
	for i, b := range p.Boards {
		t.row(fmt.Sprint(i+1), sys.Show(b.Width, units.Length, sys.LengthDecimals+1),
			sys.Show(b.Length, units.Length, sys.LengthDecimals+1), sys.Show(b.Area, units.Area, 3))
	}
	t.flush()
	return nil
}
