// Package bill draws up what it takes to make casks: the staves and heading boards, the
// hoop iron and rivets, the rush that seals the heads, the oak and the logs it comes from,
// and the cooper's hours.
package bill

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/crozeworks/cask"
	"github.com/craftbyte-dev/crozeworks/head"
	"github.com/craftbyte-dev/crozeworks/hoop"
	"github.com/craftbyte-dev/crozeworks/stave"
	"github.com/craftbyte-dev/crozeworks/wood"
)

// SteelDensity is the density of hoop iron, kg/m3.
const SteelDensity = 7850

// Spec is what to make and how.
type Spec struct {
	Entry    cask.Entry
	Count    int
	Staves   int     // a cask; zero for the even ring's usual count
	Boards   int     // in each head
	Ends     float64 // stave run past each head, metres
	Iron     float64 // hoop iron width, metres
	IronT    float64 // hoop iron thickness, metres
	Method   wood.Method
	Log      wood.Log
	Spoilage float64 // share of staves split or spoilt in raising
}

// Bill is what the casks take.
type Bill struct {
	Casks       int
	Staves      int     // blanks, spoilage included
	HeadBoards  int     // blanks
	StaveLength float64 // metres, a blank
	Oak         float64 // m3 in the finished casks
	IronLength  float64 // metres
	IronMass    float64 // kg
	Rivets      int
	Rush        float64 // metres of rush laid in the crozes
	Logs        float64 // logs of the given size to cut it all from
	Hours       float64 // the cooper's
}

// Hours a cooper takes for each cask, by its nominal size: raising, firing, crozing,
// heading and hooping. A rule of thumb from small cooperages, not a time study.
func hoursFor(litres float64) float64 { return 2 + 1.5*math.Sqrt(litres/200) }

// Draw draws up the bill.
func Draw(s Spec) (Bill, error) {
	switch {
	case s.Count < 1 || s.Count > 100000:
		return Bill{}, fmt.Errorf("make 1 to 100000 casks, not %d", s.Count)
	case s.Spoilage < 0 || s.Spoilage > 0.5:
		return Bill{}, fmt.Errorf("a spoilage of %.0f%% is out of reason", s.Spoilage*100)
	case !(s.Iron > 0) || !(s.IronT > 0):
		return Bill{}, fmt.Errorf("the hoop iron needs a width and a thickness")
	}
	c, t := s.Entry.Cask, s.Entry.Stave
	n := s.Staves
	if n == 0 {
		ring, _ := stave.Rings(c, t)
		n = int(math.Round(ring / 0.0622))
	}
	plan, err := stave.Even(c, n, t)
	if err != nil {
		return Bill{}, err
	}
	hd, err := head.Make(head.Croze(c.Head, 0.004), t, s.Boards, 1.3)
	if err != nil {
		return Bill{}, err
	}
	set, err := hoop.Set(c, t, hoop.Standard(c, s.Ends, s.Iron, s.IronT), 0.05)
	if err != nil {
		return Bill{}, err
	}
	b := Bill{Casks: s.Count, StaveLength: stave.Length(c, t, s.Ends) + 0.04}
	b.Staves = int(math.Ceil(float64(plan.Count()*s.Count) * (1 + s.Spoilage)))
	b.HeadBoards = 2 * s.Boards * s.Count
	b.Oak = float64(s.Count) * (stave.Oak(c, t, s.Ends) + 2*hd.Oak())
	b.IronLength = float64(s.Count) * hoop.Total(set)
	for _, h := range set {
		// each hoop is cut twice, one for each end; the bilge hoops' iron is the wider
		b.IronMass += float64(s.Count) * 2 * h.Length * h.Width * h.Thickness * SteelDensity
	}
	// three rivets a hoop, six hoops a cask
	b.Rivets = 18 * s.Count
	b.Rush = float64(s.Count) * 2 * math.Pi * hd.Diameter * 1.1
	b.Hours = float64(s.Count) * hoursFor(s.Entry.Nominal)
	blank := wood.Blank{Width: plan.Widest() * 1.4, Thickness: t * 1.25, Length: b.StaveLength}
	cut, err := wood.Mill(s.Log, blank, s.Method)
	if err != nil {
		return Bill{}, fmt.Errorf("the logs: %w", err)
	}
	if cut.Blanks == 0 {
		return Bill{}, fmt.Errorf("a log of that size gives no blanks")
	}
	// heading boards come from the shorter offcuts, counted here as half a stave blank each
	b.Logs = (float64(b.Staves) + float64(b.HeadBoards)/2) / float64(cut.Blanks)
	return b, nil
}
