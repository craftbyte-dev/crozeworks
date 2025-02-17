package cli

import (
	"flag"
	"fmt"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/crozeworks/cask"
	"github.com/craftbyte-dev/crozeworks/hoop"
	"github.com/craftbyte-dev/crozeworks/svg"
	"github.com/craftbyte-dev/crozeworks/units"
)

// caskSpec is how a command is told which cask: a standard size by name, or measures,
// inside or outside.
type caskSpec struct {
	name, length, bilge, head, shape *string
	outside                          *bool
	stave, headT, chime              *string
}

func caskFlags(fs *flag.FlagSet) caskSpec {
	return caskSpec{
		name:    fs.String("cask", "", "a standard size, such as barrel, hogshead or butt"),
		length:  fs.String("length", "", "the inside length head to head, such as 830 mm"),
		bilge:   fs.String("bilge", "", "the inside diameter at the bung"),
		head:    fs.String("head", "", "the inside diameter at the heads"),
		shape:   fs.String("shape", "", "spheroid, arc, spindle, paraboloid or cone (arc)"),
		outside: fs.Bool("outside", false, "the measures are taken outside, over the staves and chimes"),
		stave:   fs.String("stave", "", "stave thickness, with --outside"),
		headT:   fs.String("head-thickness", "", "head thickness, with --outside"),
		chime:   fs.String("chime", "", "chime depth from stave end to head, with --outside"),
	}
}

// resolve works out the cask the options describe. A named size may be reshaped or
// have any measure replaced.
func (s caskSpec) resolve() (cask.Cask, error) {
	var c cask.Cask
	named := *s.name != ""
	if named {
		e, err := cask.Named(*s.name)
		if err != nil {
			return c, usagef("--cask: %v", err)
		}
		c = e.Cask
	} else {
		c.Shape = cask.Arc
		if *s.length == "" || *s.bilge == "" || *s.head == "" {
			return c, usagef("name a standard --cask, or give --length, --bilge and --head")
		}
	}
	if *s.shape != "" {
		sh, err := cask.ShapeNamed(*s.shape)
		if err != nil {
			return c, usagef("--shape: %v", err)
		}
		c.Shape = sh
	}
	measures := []struct {
		text *string
		into *float64
		name string
	}{{s.length, &c.Length, "--length"}, {s.bilge, &c.Bilge, "--bilge"}, {s.head, &c.Head, "--head"}}
	for _, m := range measures {
		if *m.text == "" {
			continue
		}
		v, err := units.Positive(*m.text, units.Length)
		if err != nil {
			return c, usagef("%s: %v", m.name, err)
		}
		*m.into = v
	}
	if *s.outside {
		if named {
			return c, usagef("--outside describes measures, not a standard --cask")
		}
		var o cask.Outside
		o.Length, o.Bilge, o.Head = c.Length, c.Bilge, c.Head
		for _, m := range []struct {
			text *string
			into *float64
			name string
		}{{s.stave, &o.Stave, "--stave"}, {s.headT, &o.HeadT, "--head-thickness"}, {s.chime, &o.Chime, "--chime"}} {
			if *m.text == "" {
				return c, usagef("--outside needs --stave, --head-thickness and --chime")
			}
			v, err := units.Parse(*m.text, units.Length)
			if err != nil {
				return c, usagef("%s: %v", m.name, err)
			}
			*m.into = v
		}
		inside, err := o.Inside(c.Shape)
		if err != nil {
			return c, err
		}
		c = inside
	}
	if c.Name == "" {
		c.Name = "cask"
	}
	if err := c.Validate(); err != nil {
		return c, err
	}
	return c, nil
}

// DefaultStave is the stave thickness taken when neither a standard size nor --stave
// gives one: an inch and a sixteenth, as American barrel staves are dressed.
const DefaultStave = 0.027

// thickness is the stave thickness: --stave if given, else the standard size's, else the
// default.
func (s caskSpec) thickness() (float64, error) {
	if *s.stave != "" {
		v, err := units.Positive(*s.stave, units.Length)
		if err != nil {
			return 0, usagef("--stave: %v", err)
		}
		return v, nil
	}
	if *s.name != "" {
		if e, err := cask.Named(*s.name); err == nil {
			return e.Stave, nil
		}
	}
	return DefaultStave, nil
}

// parseList reads a list of quantities split by commas, where a unit written once at the
// end serves every bare number: "62, 70, 55 mm" or "2.5in, 60mm".
func parseList(text string, kind units.Kind) ([]float64, error) {
	parts := strings.Split(text, ",")
	last := strings.TrimSpace(parts[len(parts)-1])
	unit := strings.TrimLeft(last, "0123456789.+-eE ")
	var out []float64
	for i, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			return nil, fmt.Errorf("item %d of the list is empty", i+1)
		}
		if _, err := strconv.ParseFloat(p, 64); err == nil && unit != "" {
			p += " " + unit
		}
		v, err := units.Positive(p, kind)
		if err != nil {
			return nil, fmt.Errorf("item %d: %v", i+1, err)
		}
		out = append(out, v)
	}
	return out, nil
}

// drawCask draws a cask in section with its usual hoops, filled to a wet dip unless the
// level is negative.
func drawCask(s caskSpec, c cask.Cask, level float64, path string) error {
	thick, err := s.thickness()
	if err != nil {
		return err
	}
	const ends = 0.03
	var bands []svg.Band
	for _, h := range hoop.Standard(c, ends, 0.038, 0.0018) {
		bands = append(bands, svg.Band{At: h.At, Width: h.Width})
	}
	title := c.Name
	if level >= 0 {
		title = fmt.Sprintf("%s with a wet dip of %.0f mm", c.Name, level*1000)
	}
	return writeFile(path, svg.Profile(title, c, thick, ends, bands, level))
}
