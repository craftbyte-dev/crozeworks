package cli

import (
	"fmt"
	"sort"
	"strings"

	"github.com/craftbyte-dev/crozeworks/regauge"
	"github.com/craftbyte-dev/crozeworks/svg"
	"github.com/craftbyte-dev/crozeworks/units"
	"github.com/craftbyte-dev/crozeworks/warehouse"
)

func init() {
	register("map", command{
		summary: "where every cask lies, floor by floor and rick by rick, drawn coloured by age, fill or leak",
		usage:   "crozeworks map [--colour age|fill|leak] [--svg FILE] [--on DATE] WAREHOUSE.json",
		run:     runMap,
	})
	examples["map"] = "crozeworks map --colour leak --on 2025-03-01 examples/kilnbrae.json"
}

// colourings are the ways a map can colour its casks: the legend, and which entry a cask
// takes.
var colourings = map[string]struct {
	keys []svg.Key
	band func(f warehouse.File, c warehouse.Cask, age float64) (int, error)
}{
	"age": {
		keys: []svg.Key{{Name: "under 3 years", Colour: "#f2d48f"}, {Name: "3 to 8 years", Colour: "#d9a441"},
			{Name: "8 to 12 years", Colour: "#b5651d"}, {Name: "12 to 18 years", Colour: "#7a3e12"},
			{Name: "18 years and over", Colour: "#3e1f0a"}},
		band: func(_ warehouse.File, _ warehouse.Cask, age float64) (int, error) {
			y := age / units.Year
			for i, upto := range []float64{3, 8, 12, 18} {
				if y < upto {
					return i, nil
				}
			}
			return 4, nil
		},
	},
	"fill": {
		keys: []svg.Key{{Name: "first fill", Colour: "#d9a441"}, {Name: "second fill", Colour: "#b5651d"},
			{Name: "third fill or later", Colour: "#7a6a5a"}},
		band: func(_ warehouse.File, c warehouse.Cask, _ float64) (int, error) {
			return min(c.Fill, 3) - 1, nil
		},
	},
	"leak": {
		keys: []svg.Key{{Name: "sound", Colour: "#7fa36b"}, {Name: "leaking", Colour: "#b22222"},
			{Name: "gauged too full", Colour: "#e0a030"}, {Name: "never gauged", Colour: "#c8c0b0"}},
		band: nil, // set below, since it needs the date
	},
}

func runMap(e env, args []string) error {
	fs := flags("map")
	onText := onFlag(fs)
	colour := fs.String("colour", "age", "colour casks by age, fill or leak")
	svgPath := fs.String("svg", "", "draw the map into this SVG file")
	path, err := oneFile(fs, args)
	if err != nil {
		return err
	}
	on, err := onDate(*onText)
	if err != nil {
		return err
	}
	how, ok := colourings[*colour]
	if !ok {
		return usagef("--colour: colour by age, fill or leak, not %q", *colour)
	}
	f, _, err := loadWarehouse(path, "")
	if err != nil {
		return err
	}
	band := how.band
	if *colour == "leak" {
		band = func(f warehouse.File, c warehouse.Cask, _ float64) (int, error) {
			spans, err := regauge.Spans(f, c, on, c.Type.Stave)
			if err != nil {
				return 0, err
			}
			if len(spans) == 0 {
				return 3, nil
			}
			v, _ := regauge.DefaultLimits.JudgeCask(spans)
			return int(v), nil
		}
	}
	plans := map[int]*svg.FloorPlan{}
	for fl := 0; fl < f.Floors; fl++ {
		plans[fl] = &svg.FloorPlan{Floor: fl}
	}
	type spot struct {
		id     string
		at     warehouse.Position
		legend string
	}
	var spots []spot
	unplaced := 0
	for i, c := range f.Casks {
		if !c.At.Placed() || c.Filled.After(on) {
			if !c.At.Placed() {
				unplaced++
			}
			continue
		}
		b, err := band(f, c, c.Age(on))
		if err != nil {
			return err
		}
		plans[c.At.Floor].Marks = append(plans[c.At.Floor].Marks, svg.Mark{Rick: c.At.Rick, Tier: c.At.Tier,
			Position: c.At.Position, Label: fmt.Sprint(i + 1), Band: b})
		spots = append(spots, spot{id: c.ID, at: c.At, legend: how.keys[b].Name})
	}
	if *svgPath != "" {
		var floors []svg.FloorPlan
		for _, p := range plans {
			floors = append(floors, *p)
		}
		title := fmt.Sprintf("%s by %s, %s", f.Name, *colour, on.Format("2 January 2006"))
		if err := writeFile(*svgPath, svg.Map(title, floors, how.keys)); err != nil {
			return err
		}
	}
	sort.Slice(spots, func(i, j int) bool {
		a, b := spots[i].at, spots[j].at
		if a.Floor != b.Floor {
			return a.Floor > b.Floor
		}
		if a.Rick != b.Rick {
			return a.Rick < b.Rick
		}
		if a.Tier != b.Tier {
			return a.Tier > b.Tier
		}
		return a.Position < b.Position
	})
	floor, rick, tier := -1, "", -1
	var line []string
	flush := func() {
		if len(line) > 0 {
			fmt.Fprintf(e.stdout, "    tier %d: %s\n", tier, strings.Join(line, ", "))
			line = nil
		}
	}
	for _, s := range spots {
		if s.at.Floor != floor {
			flush()
			floor, rick, tier = s.at.Floor, "", -1
			fmt.Fprintf(e.stdout, "floor %d\n", floor)
		}
		if s.at.Rick != rick {
			flush()
			rick, tier = s.at.Rick, -1
			fmt.Fprintf(e.stdout, "  rick %s\n", rick)
		}
		if s.at.Tier != tier {
			flush()
			tier = s.at.Tier
		}
		line = append(line, fmt.Sprintf("%d %s (%s)", s.at.Position, s.id, s.legend))
	}
	flush()
	if unplaced > 0 {
		fmt.Fprintf(e.stdout, "%d casks have no place\n", unplaced)
	}
	return nil
}
