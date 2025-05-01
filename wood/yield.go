package wood

import (
	"fmt"
	"math"
)

// Log is an oak log as it comes to the stave mill.
type Log struct {
	Diameter float64 // under bark, at the small end, metres
	Length   float64
	Sapwood  float64 // width of the pale sapwood ring, which is cut away
	Core     float64 // radius of the pith and juvenile wood at the heart, also cut away
}

// Blank is a stave blank as it leaves the mill, before seasoning and jointing.
type Blank struct {
	Width     float64 // across the face, which lies along the log's radius
	Thickness float64 // which lies round the rings
	Length    float64
}

// Method is how a log is broken into staves.
type Method int

const (
	// Sawn is quarter sawing, as American white oak can be.
	Sawn Method = iota
	// Rived is splitting along the rays with a froe, as European oak must be.
	Rived
)

func (m Method) String() string {
	if m == Rived {
		return "rived"
	}
	return "sawn"
}

// Losses are the share of good blanks lost to each method's waste: saw kerfs and knots
// for sawing; for riving, the splits that wander off straight, the twisted and the knotty,
// which is why split staves cost so much more oak. The figures are mill rules of thumb.
var Losses = map[Method]float64{Sawn: 0.2, Rived: 0.58}

// kerf is what a saw cut takes, metres.
const kerf = 0.004

// Cut is what a log gives.
type Cut struct {
	Bolts    int     // stave lengths the log is cross cut into
	PerBolt  int     // good blanks from each
	Blanks   int     // in all
	Share    float64 // of the log's volume that ends as blanks
	Heart    float64 // m3 of usable heartwood
	LogCubic float64 // m3 in the log
}

// Mill works out how many blanks of a size a log gives by a method. Blanks are laid along
// the radius in rings between the core and the sapwood, as many round each ring as their
// thickness and the cuts between them allow.
func Mill(l Log, b Blank, m Method) (Cut, error) {
	switch {
	case !(l.Diameter > 0.2) || l.Diameter > 2.5:
		return Cut{}, fmt.Errorf("a log %.0f mm across is not a stave log", l.Diameter*1000)
	case !(l.Length > 0):
		return Cut{}, fmt.Errorf("a log needs a length")
	case l.Sapwood < 0 || l.Core < 0:
		return Cut{}, fmt.Errorf("the sapwood and core cannot be negative")
	case !(b.Width > 0) || !(b.Thickness > 0) || !(b.Length > 0):
		return Cut{}, fmt.Errorf("a blank needs a width, a thickness and a length")
	}
	loss, ok := Losses[m]
	if !ok {
		return Cut{}, fmt.Errorf("unknown method %v", m)
	}
	outer := l.Diameter/2 - l.Sapwood
	if outer-l.Core < b.Width {
		return Cut{}, fmt.Errorf("the heartwood is too narrow for a blank %.0f mm wide", b.Width*1000)
	}
	c := Cut{Bolts: int(math.Floor(l.Length / (b.Length + 0.02)))}
	if c.Bolts == 0 {
		return Cut{}, fmt.Errorf("a log %.2f m long is shorter than a %.2f m blank", l.Length, b.Length)
	}
	gap := kerf
	if m == Rived {
		gap = 0 // splitting takes no kerf, only the waste the losses count
	}
	raw := 0
	for r := outer; r-b.Width >= l.Core-1e-12; r -= b.Width + gap {
		mid := r - b.Width/2
		raw += int(math.Floor(2 * math.Pi * mid / (b.Thickness + gap)))
	}
	c.PerBolt = int(math.Floor(float64(raw) * (1 - loss)))
	c.Blanks = c.Bolts * c.PerBolt
	c.LogCubic = math.Pi * l.Diameter * l.Diameter / 4 * l.Length
	c.Heart = math.Pi * (outer*outer - l.Core*l.Core) * l.Length
	c.Share = float64(c.Blanks) * b.Width * b.Thickness * b.Length / c.LogCubic
	return c, nil
}

// Casks is how many casks a cut's blanks make, at staves and heading pieces a cask. A cask
// takes its staves from blanks of stave length and its heads from shorter ones, counted
// here as blanks as well.
func (c Cut) Casks(perCask int) float64 {
	if perCask <= 0 {
		return 0
	}
	return float64(c.Blanks) / float64(perCask)
}
