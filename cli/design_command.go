package cli

import (
	"fmt"
	"math"
	"strings"

	"github.com/craftbyte-dev/crozeworks/cask"
	"github.com/craftbyte-dev/crozeworks/stave"
	"github.com/craftbyte-dev/crozeworks/units"
)

func init() {
	register("design", command{
		summary: "the measures of a new cask for a volume or a space, in a standard's proportions or your own",
		usage: "crozeworks design (--volume V | --space LxH) [--like NAME | --length-ratio R --head-ratio R] " +
			"[--shape S] [--stave T] [--json]",
		run: runDesign,
	})
	examples["design"] = "crozeworks design --volume 100l --like barrel"
}

func runDesign(e env, args []string) error {
	fs := flags("design")
	override := unitsFlag(fs)
	volText := fs.String("volume", "", "the volume the cask must hold")
	spaceText := fs.String("space", "", "a space to fill, length by height, such as 1000x600 mm")
	like := fs.String("like", "barrel", "a standard size whose proportions to keep")
	lengthRatio := fs.Float64("length-ratio", 0, "length over bilge, instead of --like")
	headRatio := fs.Float64("head-ratio", 0, "head over bilge, instead of --like")
	shapeName := fs.String("shape", "", "the curve of the staves (the standard's)")
	staveText := fs.String("stave", "", "stave thickness (the standard's)")
	asJSON := fs.Bool("json", false, "write the design as JSON")
	if err := noFiles(fs, args); err != nil {
		return err
	}
	sys, err := system(*override, units.Metric)
	if err != nil {
		return err
	}
	base, err := cask.Named(*like)
	if err != nil {
		return usagef("--like: %v", err)
	}
	p := cask.Of(base.Cask)
	if (*lengthRatio == 0) != (*headRatio == 0) {
		return usagef("give both --length-ratio and --head-ratio, or neither")
	}
	if *lengthRatio != 0 {
		p.Length, p.Head = *lengthRatio, *headRatio
	}
	if *shapeName != "" {
		if p.Shape, err = cask.ShapeNamed(*shapeName); err != nil {
			return usagef("--shape: %v", err)
		}
	}
	thick := base.Stave
	if *staveText != "" {
		if thick, err = units.Positive(*staveText, units.Length); err != nil {
			return usagef("--stave: %v", err)
		}
	}
	var c cask.Cask
	switch {
	case *volText != "" && *spaceText != "":
		return usagef("give --volume or --space, not both")
	case *volText != "":
		litres, err := units.Positive(*volText, units.Volume)
		if err != nil {
			return usagef("--volume: %v", err)
		}
		if c, err = cask.Design(litres, p); err != nil {
			return err
		}
	case *spaceText != "":
		dims := strings.Split(*spaceText, "x")
		if len(dims) != 2 {
			return usagef("--space: give a length by a height, such as 1000x600 mm")
		}
		vals, err := parseList(strings.Join(dims, ","), units.Length)
		if err != nil {
			return usagef("--space: %v", err)
		}
		if c, err = cask.Fit(p, vals[0], vals[1], thick, 0.03+thick); err != nil {
			return err
		}
	default:
		return usagef("give the --volume the cask must hold, or the --space it must fit")
	}
	ring, _ := stave.Rings(c, thick)
	n := int(math.Round(ring / 0.0622))
	strain := stave.Strain(c, thick)
	outLength := c.Length + 2*(0.03+thick)
	if *asJSON {
		return writeJSON(e, map[string]any{"volume_l": round(c.Volume(), 1), "length_mm": round(c.Length*1000, 0),
			"bilge_mm": round(c.Bilge*1000, 0), "head_mm": round(c.Head*1000, 0), "shape": c.Shape.String(),
			"outside_length_mm": round(outLength*1000, 0), "outside_bilge_mm": round((c.Bilge+2*thick)*1000, 0),
			"staves": n, "strain": round(strain, 5), "grade": stave.Rate(strain).String()})
	}
	fmt.Fprintf(e.stdout, "a cask holding %s, shaped like a %s:\n", sys.Write(c.Volume(), units.Volume), base.Name)
	fmt.Fprintf(e.stdout, "  inside %s long, %s at the bilge, %s at the heads, %s\n", sys.Write(c.Length, units.Length),
		sys.Write(c.Bilge, units.Length), sys.Write(c.Head, units.Length), c.Shape)
	fmt.Fprintf(e.stdout, "  outside about %s over the chimes and %s over the bilge\n", sys.Write(outLength, units.Length),
		sys.Write(c.Bilge+2*thick, units.Length))
	fmt.Fprintf(e.stdout, "  about %d staves %s thick, which bend %s: %s\n", n, sys.Show(thick, units.Length, sys.LengthDecimals+1),
		stave.Rate(strain), stave.Rate(strain).Advice())
	fmt.Fprintf(e.stdout, "  %s for every unit of spirit\n", surfaceRatio(sys, c.SurfaceRatio()))
	return nil
}
