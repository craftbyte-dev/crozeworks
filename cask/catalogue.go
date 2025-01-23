package cask

import (
	"fmt"
	"sort"
	"strings"
)

// Entry is a standard cask size: its usual inside measures, what it is called and what
// it holds when new. No two coopers make them alike, so these are typical figures, close
// enough to plan with and to check a gauge against.
type Entry struct {
	Cask
	Aliases []string
	Nominal float64 // litres, as the trade calls it
	Stave   float64 // usual stave thickness at the bilge, metres
	Tare    float64 // usual weight empty, kg
	Wood    string  // the oak it is usually made from
	Use     string
}

var catalogue = []Entry{
	{Cask: Cask{Name: "barrel", Length: 0.829, Bilge: 0.580, Head: 0.499, Shape: Arc},
		Aliases: []string{"asb", "american standard barrel", "bourbon barrel"}, Nominal: 200,
		Stave: 0.027, Tare: 52, Wood: "american white", Use: "bourbon, then Scotch and rum"},
	{Cask: Cask{Name: "barrique", Length: 0.922, Bilge: 0.595, Head: 0.476, Shape: Arc},
		Aliases: []string{"bordeaux"}, Nominal: 225, Stave: 0.024, Tare: 46, Wood: "french sessile",
		Use: "Bordeaux wine, later cognac and whisky finishes"},
	{Cask: Cask{Name: "piece", Length: 0.862, Bilge: 0.616, Head: 0.505, Shape: Arc},
		Aliases: []string{"burgundy", "pièce"}, Nominal: 228, Stave: 0.027, Tare: 48,
		Wood: "french sessile", Use: "Burgundy wine"},
	{Cask: Cask{Name: "hogshead", Length: 0.836, Bilge: 0.643, Head: 0.566, Shape: Arc},
		Aliases: []string{"hhd", "dump hogshead"}, Nominal: 250, Stave: 0.027, Tare: 62,
		Wood: "american white", Use: "Scotch, rebuilt from barrel staves with wider heads"},
	{Cask: Cask{Name: "puncheon", Length: 0.939, Bilge: 0.869, Head: 0.730, Shape: Arc},
		Aliases: []string{"pun"}, Nominal: 500, Stave: 0.038, Tare: 105, Wood: "spanish european",
		Use: "rum and sherry, squat and wide"},
	{Cask: Cask{Name: "butt", Length: 1.120, Bilge: 0.800, Head: 0.656, Shape: Arc},
		Aliases: []string{"sherry butt", "bota"}, Nominal: 500, Stave: 0.038, Tare: 110,
		Wood: "spanish european", Use: "sherry, then Scotch"},
	{Cask: Cask{Name: "pipe", Length: 1.294, Bilge: 0.799, Head: 0.599, Shape: Arc},
		Aliases: []string{"port pipe"}, Nominal: 550, Stave: 0.038, Tare: 115,
		Wood: "portuguese european", Use: "port, long and tapered"},
	{Cask: Cask{Name: "drum", Length: 1.032, Bilge: 0.938, Head: 0.807, Shape: Arc},
		Aliases: []string{"madeira drum"}, Nominal: 650, Stave: 0.040, Tare: 130,
		Wood: "european", Use: "Madeira"},
	{Cask: Cask{Name: "quarter", Length: 0.649, Bilge: 0.519, Head: 0.446, Shape: Arc},
		Aliases: []string{"quarter cask"}, Nominal: 125, Stave: 0.025, Tare: 32,
		Wood: "american white", Use: "a quarter of a butt, for fast maturing"},
	{Cask: Cask{Name: "octave", Length: 0.529, Bilge: 0.407, Head: 0.342, Shape: Arc},
		Nominal: 62, Stave: 0.025, Tare: 21, Wood: "spanish european",
		Use: "an eighth of a butt, for finishing"},
	{Cask: Cask{Name: "kilderkin", Length: 0.584, Bilge: 0.449, Head: 0.368, Shape: Arc},
		Aliases: []string{"kil"}, Nominal: 81.8, Stave: 0.025, Tare: 23, Wood: "european",
		Use: "ale, 18 imperial gallons"},
	{Cask: Cask{Name: "firkin", Length: 0.463, Bilge: 0.356, Head: 0.292, Shape: Arc},
		Aliases: []string{"fir"}, Nominal: 40.9, Stave: 0.022, Tare: 15, Wood: "european",
		Use: "ale, 9 imperial gallons"},
}

// Catalogue lists the standard sizes, smallest first.
func Catalogue() []Entry {
	out := append([]Entry(nil), catalogue...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Nominal < out[j].Nominal })
	return out
}

// Named finds a standard size by its name or one of its other names.
func Named(name string) (Entry, error) {
	n := strings.ToLower(strings.TrimSpace(name))
	for _, e := range catalogue {
		if e.Name == n {
			return e, nil
		}
		for _, a := range e.Aliases {
			if a == n {
				return e, nil
			}
		}
	}
	names := make([]string, len(catalogue))
	for i, e := range catalogue {
		names[i] = e.Name
	}
	sort.Strings(names)
	return Entry{}, fmt.Errorf("no standard cask %q (%s)", name, strings.Join(names, ", "))
}

// Nearest is the standard size whose nominal volume is closest to a volume in litres.
func Nearest(litres float64) Entry {
	best := catalogue[0]
	for _, e := range catalogue[1:] {
		if abs(e.Nominal-litres) < abs(best.Nominal-litres) {
			best = e
		}
	}
	return best
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
