package cli

import (
	"fmt"
	"math"
	"strings"

	"github.com/craftbyte-dev/crozeworks/stave"
	"github.com/craftbyte-dev/crozeworks/units"
)

func init() {
	register("staves", command{
		summary: "the staves for a cask: how many, how wide at bilge and head, and how hard to bend",
		usage:   "crozeworks staves CASK [--count N | --widths LIST] [--stave T] [--ends E] [--narrowest W] [--json]",
		run:     runStaves,
	})
	examples["staves"] = `crozeworks staves --cask barrel --widths "62,71,58,80,66,74,69,77,60,72 mm"`
}

func runStaves(e env, args []string) error {
	fs := flags("staves")
	spec := caskFlags(fs)
	override := unitsFlag(fs)
	count := fs.Int("count", 0, "this many staves alike (32 for a barrel's ring if no widths)")
	widthsText := fs.String("widths", "", "the bilge widths of the staves to hand, in order, used over and over")
	endsText := fs.String("ends", "30 mm", "how far each stave runs past the head to make the chime")
	narrowText := fs.String("narrowest", "30 mm", "the narrowest closing stave worth jointing")
	asJSON := fs.Bool("json", false, "write the plan as JSON, in millimetres")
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
	thick, err := spec.thickness()
	if err != nil {
		return err
	}
	ends, err := units.Parse(*endsText, units.Length)
	if err != nil || ends < 0 {
		return usagef("--ends: give a length of zero or more")
	}
	narrowest, err := units.Parse(*narrowText, units.Length)
	if err != nil {
		return usagef("--narrowest: %v", err)
	}
	var plan stave.Plan
	switch {
	case *count != 0 && *widthsText != "":
		return usagef("give --count or --widths, not both")
	case *widthsText != "":
		widths, err := parseList(*widthsText, units.Length)
		if err != nil {
			return usagef("--widths: %v", err)
		}
		// the widths to hand are taken in turn and over again, as a stack of staves would be
		ring, _ := stave.Rings(c, thick)
		var supply []float64
		for sum := 0.0; sum < 2*ring; {
			for _, w := range widths {
				supply = append(supply, w)
				sum += w
			}
		}
		if plan, err = stave.Fit(c, supply, thick, narrowest); err != nil {
			return err
		}
	default:
		n := *count
		if n == 0 {
			// about 62 mm a stave at the bilge, the usual for a barrel
			ring, _ := stave.Rings(c, thick)
			n = int(math.Round(ring / 0.0622))
		}
		if plan, err = stave.Even(c, n, thick); err != nil {
			return err
		}
	}
	length := stave.Length(c, thick, ends)
	strain := stave.Strain(c, thick)
	grade := stave.Rate(strain)
	oak := stave.Oak(c, thick, ends)
	if *asJSON {
		rows := make([]map[string]any, len(plan.Staves))
		for i, s := range plan.Staves {
			rows[i] = map[string]any{"bilge_mm": round(s.Bilge*1000, 1), "head_mm": round(s.Head*1000, 1), "cut": s.Cut}
		}
		return writeJSON(e, map[string]any{"cask": c.Name, "count": plan.Count(), "thickness_mm": round(thick*1000, 1),
			"bevel_deg": round(stave.Bevel(plan.Count()), 3), "taper": round(stave.Taper(c, thick), 4),
			"length_mm": round(length*1000, 0), "rise_mm": round(stave.Rise(c)*1000, 1),
			"strain": round(strain, 5), "grade": grade.String(), "oak_m3": round(oak, 4), "staves": rows})
	}
	ring, head := stave.Rings(c, thick)
	fmt.Fprintf(e.stdout, "%s: %d staves %s thick, %s long\n", c.Name, plan.Count(),
		sys.Show(thick, units.Length, sys.LengthDecimals+1), sys.Write(length, units.Length))
	fmt.Fprintf(e.stdout, "  ring %s round at the bilge and %s at the croze; every stave narrows to %s%%\n",
		sys.Write(ring, units.Length), sys.Write(head, units.Length), number(stave.Taper(c, thick)*100, 1))
	fmt.Fprintf(e.stdout, "  edges planed to %s degrees from the face for %d staves\n",
		number(stave.Bevel(plan.Count()), 2), plan.Count())
	fmt.Fprintf(e.stdout, "  bent with a rise of %s, stretching the outer face %s%%: %s, %s\n",
		sys.Show(stave.Rise(c), units.Length, sys.LengthDecimals+1), number(strain*100, 2), grade, grade.Advice())
	fmt.Fprintf(e.stdout, "  about %s of oak in the staves\n\n", strings.TrimSpace(number(oak*1000, 1)+" litres"))
	if *widthsText == "" {
		s := plan.Staves[0]
		fmt.Fprintf(e.stdout, "  each %s at the bilge, %s at the croze\n", sys.Show(s.Bilge, units.Length, sys.LengthDecimals+1),
			sys.Show(s.Head, units.Length, sys.LengthDecimals+1))
		return nil
	}
	t := newTable(e.stdout, "stave", "bilge", "croze", "")
	for i, s := range plan.Staves {
		mark := ""
		if s.Cut {
			mark = "cut to close"
		}
		t.row(fmt.Sprint(i+1), sys.Show(s.Bilge, units.Length, sys.LengthDecimals+1),
			sys.Show(s.Head, units.Length, sys.LengthDecimals+1), mark)
	}
	t.flush()
	return nil
}
