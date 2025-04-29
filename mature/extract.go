package mature

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/crozeworks/wood"
)

// Wood is what a cask's oak has to give: its species, its toast or char, how many times
// it has been filled before, and what it held last.
type Wood struct {
	Species wood.Species
	Finish  wood.Finish
	Fill    int     // 1 for a new cask
	Seasons string  // what it held before: bourbon, sherry, wine, port, rum, or none
	Ratio   float64 // wetted surface for each litre, cm2/l
	// Restored is the share of its lost activity a treatment has brought back, and Burnt
	// the share of its previous contents a treatment has burnt away.
	Restored, Burnt float64
}

// Extract is what the spirit has taken from the wood, as indices against what a new
// raw American barrel gives of each in full. Cleaned is the share of new make's sulphury
// notes the char has taken out, 0 to 1.
type Extract struct {
	Day                                      float64
	Colour, Vanillin, Lactone, Tannin, Sweet float64
	Contents, Cleaned                        float64
}

// rates are how fast each part comes out at 15 C in a barrel at 63.5%, a year.
var rates = struct{ colour, vanillin, lactone, tannin, sweet, contents, clean float64 }{
	colour: 0.25, vanillin: 0.18, lactone: 0.35, tannin: 0.3, sweet: 0.2, contents: 0.6, clean: 1.4,
}

// barrelRatio is a barrel's surface for each litre, against which smaller and larger
// casks are judged.
const barrelRatio = 92.0

// seasons is how much of each previous contents the wood still holds for a first refill.
var seasons = map[string]float64{"": 0, "none": 0, "bourbon": 0.6, "sherry": 1, "wine": 0.7, "port": 0.9,
	"rum": 0.5, "madeira": 0.8, "cognac": 0.5}

// Depletion is the share of its first fill's activity the oak keeps by a fill: about half
// for a second fill, a quarter for a third.
func Depletion(fill int) float64 {
	if fill < 1 {
		fill = 1
	}
	return math.Exp(-0.65 * float64(fill-1))
}

// Warmth is how much faster the wood gives at a temperature than at 15 C: twice as fast
// for every ten degrees.
func Warmth(t float64) float64 { return math.Pow(2, (t-15)/10) }

// Validate refuses wood the model cannot follow.
func (w Wood) Validate() error {
	if _, ok := seasons[w.Seasons]; !ok {
		return fmt.Errorf("no previous contents %q: use none, bourbon, sherry, wine, port, rum, madeira or cognac", w.Seasons)
	}
	if !(w.Ratio > 0) {
		return fmt.Errorf("the wood needs the cask's surface for each litre")
	}
	if w.Fill < 1 {
		return fmt.Errorf("the first fill is 1, not %d", w.Fill)
	}
	if !w.Species.Tight {
		return fmt.Errorf("%s oak will not hold spirit", w.Species.Name)
	}
	return nil
}

// Draw follows what the wood gives a spirit of a strength in some air over some days,
// with a line at the fill and past every interval. The previous contents come out of the
// surface the first fill after them, and what a fill takes out leaves less for the next.
func Draw(w Wood, air Air, abv float64, days int, interval float64) ([]Extract, error) {
	if err := w.Validate(); err != nil {
		return nil, err
	}
	if days < 0 || !(interval >= 1) {
		return nil, fmt.Errorf("follow a cask for whole days, reporting at least every day")
	}
	if abv <= 0.2 || abv > 0.9 {
		return nil, fmt.Errorf("the model follows spirit between 20 and 90 percent, not %.1f%%", abv*100)
	}
	e := w.Finish.Effect()
	s := w.Species
	dep := w.Activity()
	potential := Extract{
		Colour: 100 * e.Colour * dep, Vanillin: 100 * s.Vanillin * e.Vanillin * dep,
		Lactone: 100 * s.Lactone * e.Lactone * dep, Tannin: 100 * s.Tannin * e.Tannin * dep,
		Sweet: 100 * e.Sweet * dep,
	}
	if w.Fill == 2 {
		potential.Contents = 100 * seasons[w.Seasons]
	} else if w.Fill > 2 {
		potential.Contents = 100 * seasons[w.Seasons] * Depletion(w.Fill-1)
	}
	potential.Contents *= 1 - w.Burnt
	// stronger spirit takes more of what dissolves in alcohol, weaker more of what
	// dissolves in water
	lignin := math.Sqrt(abv / 0.635)
	watery := math.Sqrt((1 - abv) / 0.365)
	size := w.Ratio / barrelRatio
	var dose float64 // years at 15 C in a barrel
	out := []Extract{{}}
	for d := 1; d <= days; d++ {
		dose += Warmth(air(float64(d)).Temp) * size / 365.25
		crossed := math.Floor(float64(d)/interval) > math.Floor(float64(d-1)/interval)
		if !crossed && d != days {
			continue
		}
		got := func(p, k float64) float64 { return p * (1 - math.Exp(-k*dose)) }
		out = append(out, Extract{
			Day:      float64(d),
			Colour:   got(potential.Colour, rates.colour*lignin),
			Vanillin: got(potential.Vanillin, rates.vanillin*lignin),
			Lactone:  got(potential.Lactone, rates.lactone*lignin),
			Tannin:   got(potential.Tannin, rates.tannin*watery),
			Sweet:    got(potential.Sweet, rates.sweet*watery),
			Contents: got(potential.Contents, rates.contents),
			// a raw cask still cleans a little through its wood; char does most of it
			Cleaned: 1 - math.Exp(-rates.clean*(0.1+e.Filter)*dose),
		})
	}
	return out, nil
}
