// Package wood describes the oaks casks are made from and how their staves season.
//
// White oaks hold spirit because their vessels block with tyloses as the heartwood
// forms, so a stave sawn across them stays tight; red oaks have none and leak like a
// straw. American white oak can be sawn; the European oaks must be split along the rays
// to keep the vessels closed, which wastes most of the log. The flavour figures are
// relative, 0 to 1 against the richest species, from the patterns tasting and analysis
// agree on rather than any one measurement.
package wood

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Species is an oak, or another cask wood.
type Species struct {
	Name       string
	Latin      string
	Density    float64 // kg/m3 seasoned, at about 12 percent moisture
	Tangential float64 // shrinkage across the face from green to oven dry, share
	Radial     float64 // shrinkage through the thickness from green to oven dry, share
	Tannin     float64 // relative, 0 to 1
	Lactone    float64 // relative oak lactone, the coconut note
	Vanillin   float64 // relative vanillin after toasting
	Sawn       bool    // can be sawn into staves; otherwise must be split
	Tight      bool    // holds spirit
	Note       string
}

var species = []Species{
	{Name: "american white", Latin: "Quercus alba", Density: 755, Tangential: 0.105, Radial: 0.056,
		Tannin: 0.35, Lactone: 1, Vanillin: 0.9, Sawn: true, Tight: true,
		Note: "sweet, coconut and vanilla; the bourbon barrel"},
	{Name: "french sessile", Latin: "Quercus petraea", Density: 710, Tangential: 0.095, Radial: 0.045,
		Tannin: 0.6, Lactone: 0.6, Vanillin: 1, Tight: true,
		Note: "tight grained and aromatic; the forests of the centre of France"},
	{Name: "european", Latin: "Quercus robur", Density: 720, Tangential: 0.09, Radial: 0.045,
		Tannin: 1, Lactone: 0.25, Vanillin: 0.7, Tight: true,
		Note: "open grained and tannic; Limousin, Spain and the Baltic"},
	{Name: "spanish european", Latin: "Quercus robur", Density: 730, Tangential: 0.09, Radial: 0.045,
		Tannin: 0.95, Lactone: 0.25, Vanillin: 0.65, Tight: true,
		Note: "the sherry butt, seasoned with wine before it holds spirit"},
	{Name: "portuguese european", Latin: "Quercus robur", Density: 730, Tangential: 0.09, Radial: 0.045,
		Tannin: 0.9, Lactone: 0.3, Vanillin: 0.65, Tight: true, Note: "port pipes"},
	{Name: "hungarian", Latin: "Quercus petraea", Density: 720, Tangential: 0.095, Radial: 0.045,
		Tannin: 0.65, Lactone: 0.55, Vanillin: 0.85, Tight: true, Note: "Zemplén oak, close to French"},
	{Name: "oregon", Latin: "Quercus garryana", Density: 800, Tangential: 0.09, Radial: 0.044,
		Tannin: 0.5, Lactone: 0.85, Vanillin: 0.8, Sawn: true, Tight: true,
		Note: "dense and slow grown; the Pacific north west"},
	{Name: "mizunara", Latin: "Quercus crispula", Density: 680, Tangential: 0.1, Radial: 0.05,
		Tannin: 0.3, Lactone: 0.9, Vanillin: 0.6, Tight: true,
		Note: "Japanese oak, prone to leak; sandalwood and incense"},
	{Name: "chestnut", Latin: "Castanea sativa", Density: 590, Tangential: 0.064, Radial: 0.043,
		Tannin: 0.8, Lactone: 0, Vanillin: 0.4, Sawn: true, Tight: true,
		Note: "once common for wine and cider; tannic, no lactone"},
	{Name: "red", Latin: "Quercus rubra", Density: 700, Tangential: 0.086, Radial: 0.04,
		Tannin: 0.4, Lactone: 0.2, Vanillin: 0.5, Sawn: true,
		Note: "open vessels with no tyloses: it will not hold spirit"},
}

// List is every species, by name.
func List() []Species {
	out := append([]Species(nil), species...)
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Named finds a species by its name or its Latin name. Several European oaks share a
// Latin name, so the Latin finds the first of them.
func Named(name string) (Species, error) {
	n := strings.ToLower(strings.TrimSpace(name))
	for _, s := range species {
		if s.Name == n || strings.ToLower(s.Latin) == n {
			return s, nil
		}
	}
	return Species{}, fmt.Errorf("no cask wood %q (%s)", name, strings.Join(Names(), ", "))
}

// Names lists the species names in order.
func Names() []string {
	out := make([]string, len(species))
	for i, s := range species {
		out[i] = s.Name
	}
	sort.Strings(out)
	return out
}

// Shrink is how much a stave shrinks across its face as it dries from one moisture
// content to another, as a share of its width. Below the fibre saturation point, about
// 28 percent, oak shrinks roughly in proportion to the water it loses; above it, not at
// all.
func (s Species) Shrink(from, to float64) float64 {
	const fsp = 0.28
	clip := func(m float64) float64 { return math.Max(0, math.Min(fsp, m)) }
	return s.Tangential * (clip(from) - clip(to)) / fsp
}

// Seasoning is how long staves lie out in the stack and what that does to them.
type Seasoning struct {
	Moisture float64 // share of the oven dry weight
	Leached  float64 // share of the harsh tannins the rain has washed out
}

// Season follows a stave of a thickness, metres, laid out green at a moisture for some
// months towards the moisture the weather settles wood at. Drying slows with the square
// of the thickness: a stave of an inch comes near the weather in about a year. The rain
// washes out the harshest tannins at the same time, about half in eighteen months.
func Season(thickness, green, weather, months float64) (Seasoning, error) {
	switch {
	case !(thickness > 0) || thickness > 0.1:
		return Seasoning{}, fmt.Errorf("a stave %.0f mm thick is not a stave", thickness*1000)
	case green < weather || weather < 0.05 || weather > 0.25:
		return Seasoning{}, fmt.Errorf("green wood is wetter than the weather leaves it, which is 5 to 25 percent")
	case months < 0:
		return Seasoning{}, fmt.Errorf("months cannot be negative")
	}
	tau := 3.6 * math.Pow(thickness/0.0254, 2)
	return Seasoning{
		Moisture: weather + (green-weather)*math.Exp(-months/tau),
		Leached:  1 - math.Exp(-months*math.Ln2/18),
	}, nil
}

// Ready is how many months a stave takes to come within two points of the weather.
func Ready(thickness, green, weather float64) float64 {
	tau := 3.6 * math.Pow(thickness/0.0254, 2)
	if green-weather <= 0.02 {
		return 0
	}
	return tau * math.Log((green-weather)/0.02)
}
