package cli

import (
	"fmt"
	"strings"

	"github.com/craftbyte-dev/crozeworks/blend"
	"github.com/craftbyte-dev/crozeworks/strength"
	"github.com/craftbyte-dev/crozeworks/units"
	"github.com/craftbyte-dev/crozeworks/warehouse"
)

func init() {
	register("blend", command{
		summary: "a vatting of casks or parts: its volume after the shrink, strength and age",
		usage:   "crozeworks blend (--part \"NAME, VOLUME, STRENGTH[, AGE]\" ... | --casks IDS WAREHOUSE.json [--on DATE]) [--json]",
		run:     runBlend,
	})
	examples["blend"] = "crozeworks blend --casks KB-0412,KB-0688,KB-1020 --on 2025-03-01 examples/kilnbrae.json"
}

// listFlag gathers a flag given more than once.
type listFlag []string

func (l *listFlag) String() string     { return strings.Join(*l, "; ") }
func (l *listFlag) Set(v string) error { *l = append(*l, v); return nil }

// parsePart reads "name, volume, strength[, age]".
func parsePart(text string) (blend.Part, error) {
	fields := strings.Split(text, ",")
	if len(fields) < 3 || len(fields) > 4 {
		return blend.Part{}, fmt.Errorf("%q should be a name, a volume, a strength and maybe an age", text)
	}
	for i := range fields {
		fields[i] = strings.TrimSpace(fields[i])
	}
	p := blend.Part{Name: fields[0]}
	var err error
	if p.Litres, err = units.Positive(fields[1], units.Volume); err != nil {
		return p, err
	}
	if p.Strength, err = strength.Parse(fields[2]); err != nil {
		return p, err
	}
	if len(fields) == 4 {
		if p.Age, err = units.Parse(fields[3], units.Duration); err != nil {
			return p, err
		}
	}
	return p, nil
}

// fromCask is what a cask holds on a date as a part: its last gauge, or its fill.
func fromCask(c warehouse.Cask, g warehouse.Gauge, gauged bool, age float64) blend.Part {
	p := blend.Part{Name: c.ID, Litres: c.Volume, Strength: c.Strength, Age: age}
	if gauged {
		p.Litres = g.Volume
		if g.Strength > 0 {
			p.Strength = g.Strength
		}
	}
	return p
}

func runBlend(e env, args []string) error {
	fs := flags("blend")
	override := unitsFlag(fs)
	onText := onFlag(fs)
	var partTexts listFlag
	fs.Var(&partTexts, "part", "a part: name, volume, strength and an optional age; give it once for each")
	casksText := fs.String("casks", "", "the ids of the casks to vat from a warehouse file, split by commas")
	asJSON := fs.Bool("json", false, "write the vatting as JSON")
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	sys, err := system(*override, units.Metric)
	if err != nil {
		return err
	}
	var parts []blend.Part
	switch {
	case len(partTexts) > 0 && *casksText != "":
		return usagef("give --part or --casks, not both")
	case len(partTexts) > 0:
		if len(files) > 0 {
			return usagef("--part takes no warehouse file")
		}
		for _, text := range partTexts {
			p, err := parsePart(text)
			if err != nil {
				return usagef("--part: %v", err)
			}
			parts = append(parts, p)
		}
	case *casksText != "":
		if len(files) != 1 {
			return usagef("--casks needs one warehouse file")
		}
		on, err := onDate(*onText)
		if err != nil {
			return err
		}
		f, fsys, err := loadWarehouse(files[0], *override)
		if err != nil {
			return err
		}
		sys = fsys
		byID := map[string]warehouse.Cask{}
		for _, c := range f.Casks {
			byID[c.ID] = c
		}
		for _, id := range strings.Split(*casksText, ",") {
			c, ok := byID[strings.TrimSpace(id)]
			if !ok {
				return fmt.Errorf("no cask %q in %s", strings.TrimSpace(id), f.Name)
			}
			if c.Filled.After(on) {
				return fmt.Errorf("cask %s is not filled until %s", c.ID, c.Filled.Format(warehouse.DateLayout))
			}
			g, ok := c.Latest(on)
			parts = append(parts, fromCask(c, g, ok, c.Age(on)))
		}
	default:
		return usagef("give the parts with --part, or --casks and a warehouse file")
	}
	r, err := blend.Vat(parts)
	if err != nil {
		return err
	}
	if *asJSON {
		return writeJSON(e, map[string]any{"parts": len(parts), "volume_l": round(r.Litres, 2),
			"strength": round(r.Strength, 4), "alcohol_lpa": round(r.Alcohol, 2), "shrink_l": round(r.Shrink, 3),
			"youngest_days": round(r.Youngest, 0), "mean_age_days": round(r.MeanAge, 0)})
	}
	t := newTable(e.stdout, "part", "volume", "strength", "alcohol", "age")
	for _, p := range parts {
		t.row(p.Name, sys.Write(p.Litres, units.Volume), strength.Percent(p.Strength),
			number(p.Litres*p.Strength, 1)+" lpa", units.Age(p.Age))
	}
	t.flush()
	fmt.Fprintf(e.stdout, "\nvatted: %s at %s, %s litres of pure alcohol\n", sys.Write(r.Litres, units.Volume),
		strength.Percent(r.Strength), number(r.Alcohol, 1))
	fmt.Fprintf(e.stdout, "  %s lost to the shrink of mixing\n", sys.Show(r.Shrink, units.Volume, 3))
	fmt.Fprintf(e.stdout, "  may state %s; the mean age by alcohol is %s\n", units.Age(r.Youngest), units.Age(r.MeanAge))
	return nil
}
