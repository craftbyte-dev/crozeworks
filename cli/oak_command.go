package cli

import (
	"fmt"
	"strings"

	"github.com/craftbyte-dev/crozeworks/units"
	"github.com/craftbyte-dev/crozeworks/wood"
)

func init() {
	register("oak", command{
		summary: "the cask oaks, how long a stave takes to season, and how many staves a log gives",
		usage: "crozeworks oak [--season --thickness T [--months M]] [--log D --length L [--method sawn|rived] " +
			"[--blank WxTxL] [--per-cask N]] [--json]",
		run: runOak,
	})
	examples["oak"] = "crozeworks oak --log 650mm --length 4m --method rived"
}

func runOak(e env, args []string) error {
	fs := flags("oak")
	override := unitsFlag(fs)
	season := fs.Bool("season", false, "season a stave")
	thickText := fs.String("thickness", "32 mm", "the stave's thickness as it is stacked")
	months := fs.Float64("months", 0, "months in the stack (until it is ready)")
	green := fs.Float64("green", 70, "percent moisture of the green wood")
	weather := fs.Float64("weather", 15, "percent moisture the weather settles wood at")
	logText := fs.String("log", "", "a log's diameter under bark, to mill")
	lengthText := fs.String("length", "4 m", "the log's length")
	sapText := fs.String("sapwood", "30 mm", "the width of sapwood to cut away")
	coreText := fs.String("core", "40 mm", "the radius of the heart to cut away")
	methodText := fs.String("method", "sawn", "sawn or rived")
	blankText := fs.String("blank", "90x32x950 mm", "the stave blank, width by thickness by length")
	perCask := fs.Int("per-cask", 40, "blanks a cask takes, staves and heading pieces")
	asJSON := fs.Bool("json", false, "write the result as JSON")
	if err := noFiles(fs, args); err != nil {
		return err
	}
	sys, err := system(*override, units.Metric)
	if err != nil {
		return err
	}
	switch {
	case *season && *logText != "":
		return usagef("give --season or --log, not both")
	case *season:
		thick, err := units.Positive(*thickText, units.Length)
		if err != nil {
			return usagef("--thickness: %v", err)
		}
		ready := wood.Ready(thick, *green/100, *weather/100)
		m := *months
		if m == 0 {
			m = ready
		}
		s, err := wood.Season(thick, *green/100, *weather/100, m)
		if err != nil {
			return err
		}
		if *asJSON {
			return writeJSON(e, map[string]any{"months": round(m, 1), "moisture": round(s.Moisture, 4),
				"leached": round(s.Leached, 3), "ready_months": round(ready, 1)})
		}
		fmt.Fprintf(e.stdout, "a stave %s thick stacked green at %s%%:\n", sys.Show(thick, units.Length, sys.LengthDecimals+1),
			number(*green, 0))
		fmt.Fprintf(e.stdout, "  comes within two points of the weather's %s%% in %s months\n", number(*weather, 0), number(ready, 0))
		fmt.Fprintf(e.stdout, "  after %s months it is at %s%%, with %s%% of its harsh tannin washed out\n", number(m, 0),
			number(s.Moisture*100, 1), number(s.Leached*100, 0))
		return nil
	case *logText != "":
		var l wood.Log
		for _, q := range []struct {
			text string
			into *float64
			name string
		}{{*logText, &l.Diameter, "--log"}, {*lengthText, &l.Length, "--length"}, {*sapText, &l.Sapwood, "--sapwood"},
			{*coreText, &l.Core, "--core"}} {
			if *q.into, err = units.Parse(q.text, units.Length); err != nil {
				return usagef("%s: %v", q.name, err)
			}
		}
		b, err := parseBlank(*blankText)
		if err != nil {
			return usagef("--blank: %v", err)
		}
		m := map[string]wood.Method{"sawn": wood.Sawn, "rived": wood.Rived, "split": wood.Rived}
		method, ok := m[strings.ToLower(*methodText)]
		if !ok {
			return usagef("--method: sawn or rived, not %q", *methodText)
		}
		c, err := wood.Mill(l, b, method)
		if err != nil {
			return err
		}
		if *asJSON {
			return writeJSON(e, map[string]any{"bolts": c.Bolts, "per_bolt": c.PerBolt, "blanks": c.Blanks,
				"share": round(c.Share, 4), "casks": round(c.Casks(*perCask), 2), "log_m3": round(c.LogCubic, 3)})
		}
		fmt.Fprintf(e.stdout, "a log %s across and %s long, %s:\n", sys.Write(l.Diameter, units.Length),
			sys.Show(l.Length, units.Length, sys.LengthDecimals), method)
		fmt.Fprintf(e.stdout, "  %d bolts of %d blanks, %d in all, %s%% of the log\n", c.Bolts, c.PerBolt, c.Blanks,
			number(c.Share*100, 0))
		fmt.Fprintf(e.stdout, "  enough for %s casks at %d blanks a cask\n", number(c.Casks(*perCask), 1), *perCask)
		return nil
	}
	list := wood.List()
	if *asJSON {
		return writeJSON(e, list)
	}
	t := newTable(e.stdout, "oak", "latin", "kg/m3", "tannin", "coconut", "vanilla", "staves", "")
	for _, s := range list {
		how := "split"
		if s.Sawn {
			how = "sawn"
		}
		if !s.Tight {
			how = "leaks"
		}
		t.row(s.Name, s.Latin, number(s.Density, 0), number(s.Tannin, 2), number(s.Lactone, 2), number(s.Vanillin, 2),
			how, s.Note)
	}
	t.flush()
	return nil
}

// parseBlank reads a blank written width by thickness by length, as "90x32x950 mm".
func parseBlank(text string) (wood.Blank, error) {
	t := strings.TrimSpace(text)
	parts := strings.Split(t, "x")
	if len(parts) != 3 {
		return wood.Blank{}, fmt.Errorf("%q should be width by thickness by length, such as 90x32x950 mm", text)
	}
	vals, err := parseList(strings.Join(parts, ","), units.Length)
	if err != nil {
		return wood.Blank{}, err
	}
	return wood.Blank{Width: vals[0], Thickness: vals[1], Length: vals[2]}, nil
}
