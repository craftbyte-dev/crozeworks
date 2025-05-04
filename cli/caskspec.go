package cli

import (
	"flag"
	"fmt"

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
	if err := readOpts(units.Length, true, true, opt{"--length", *s.length, &c.Length},
		opt{"--bilge", *s.bilge, &c.Bilge}, opt{"--head", *s.head, &c.Head}); err != nil {
		return c, err
	}
	if *s.outside {
		if named {
			return c, usagef("--outside describes measures, not a standard --cask")
		}
		var o cask.Outside
		o.Length, o.Bilge, o.Head = c.Length, c.Bilge, c.Head
		if *s.stave == "" || *s.headT == "" || *s.chime == "" {
			return c, usagef("--outside needs --stave, --head-thickness and --chime")
		}
		if err := readOpts(units.Length, false, false, opt{"--stave", *s.stave, &o.Stave},
			opt{"--head-thickness", *s.headT, &o.HeadT}, opt{"--chime", *s.chime, &o.Chime}); err != nil {
			return c, err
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
