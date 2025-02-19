package wood

import (
	"fmt"
	"strings"
)

// Fire is a level of toasting or charring the inside of a cask is given.
//
// Wine casks are toasted: the raised cask is set over a small fire for half an hour or
// more, which breaks lignin down towards vanillin and the hemicelluloses to caramel,
// while cooking off some lactone and tannin. Spirit casks are charred: flame is let into
// the cask for under a minute, leaving a crust of charcoal that takes sulphury notes out
// of new spirit, with a red layer of caramelised wood under it.
type Fire struct {
	Name    string
	Char    bool
	Seconds float64 // over the fire, or in the flame for a char
	Depth   float64 // how deep it reaches into the stave, metres
	Effect  Effect
}

// Effect is what a fire does to what the oak gives, against raw oak as 1. Smoke and
// Filter start from nothing and run to 1.
type Effect struct {
	Vanillin, Lactone, Tannin, Colour, Sweet float64
	Smoke, Filter                            float64
}

// The figures are a cooper's and blender's judgement of the usual direction and size of
// each change, not measurements of one cask.
var fires = []Fire{
	{Name: "none", Effect: Effect{1, 1, 1, 1, 1, 0, 0}},
	{Name: "light", Seconds: 25 * 60, Depth: 0.002, Effect: Effect{1.6, 1.15, 0.9, 1.4, 1.3, 0.1, 0}},
	{Name: "medium", Seconds: 35 * 60, Depth: 0.003, Effect: Effect{2.2, 1, 0.75, 1.8, 1.6, 0.25, 0}},
	{Name: "medium plus", Seconds: 42 * 60, Depth: 0.004, Effect: Effect{2.4, 0.8, 0.65, 2, 1.7, 0.4, 0}},
	{Name: "heavy", Seconds: 55 * 60, Depth: 0.005, Effect: Effect{2, 0.5, 0.5, 2.2, 1.6, 0.7, 0}},
	{Name: "char 1", Char: true, Seconds: 15, Depth: 0.0008, Effect: Effect{1.8, 0.9, 0.8, 1.8, 1.5, 0.4, 0.4}},
	{Name: "char 2", Char: true, Seconds: 30, Depth: 0.0015, Effect: Effect{2, 0.85, 0.75, 2.1, 1.7, 0.5, 0.6}},
	{Name: "char 3", Char: true, Seconds: 35, Depth: 0.002, Effect: Effect{2.1, 0.8, 0.7, 2.4, 1.85, 0.6, 0.8}},
	{Name: "char 4", Char: true, Seconds: 55, Depth: 0.003, Effect: Effect{2, 0.75, 0.65, 2.6, 2, 0.7, 1}},
}

// Fires lists the levels, toasts then chars, lightest first.
func Fires() []Fire { return append([]Fire(nil), fires...) }

// FireNamed reads a level: "medium plus", "m+", "char 3", "#3", "alligator" and so on.
func FireNamed(name string) (Fire, error) {
	n := strings.ToLower(strings.Join(strings.Fields(name), " "))
	alias := map[string]string{
		"": "none", "raw": "none", "untoasted": "none", "l": "light", "m": "medium", "m+": "medium plus",
		"mplus": "medium plus", "h": "heavy", "#1": "char 1", "#2": "char 2", "#3": "char 3", "#4": "char 4",
		"alligator": "char 4", "char1": "char 1", "char2": "char 2", "char3": "char 3", "char4": "char 4",
	}
	if a, ok := alias[n]; ok {
		n = a
	}
	for _, f := range fires {
		if f.Name == n {
			return f, nil
		}
	}
	return Fire{}, fmt.Errorf("no toast or char %q: use none, light, medium, medium plus, heavy or char 1 to 4", name)
}

// Finish is a cask's inside: a toast, a char, or a toast then a char, as some spirit
// casks are given both.
type Finish struct {
	Toast, Char Fire
}

// ParseFinish reads a finish such as "medium", "char 3" or "medium plus, char 2".
func ParseFinish(text string) (Finish, error) {
	var f Finish
	none, _ := FireNamed("none")
	f.Toast, f.Char = none, none
	for _, part := range strings.Split(text, ",") {
		fire, err := FireNamed(part)
		if err != nil {
			return Finish{}, err
		}
		switch {
		case fire.Name == "none":
		case fire.Char && f.Char.Name != "none", !fire.Char && f.Toast.Name != "none":
			return Finish{}, fmt.Errorf("%q gives two toasts or two chars", text)
		case fire.Char:
			f.Char = fire
		default:
			f.Toast = fire
		}
	}
	return f, nil
}

// String names the finish.
func (f Finish) String() string {
	switch {
	case f.Toast.Name != "none" && f.Char.Name != "none":
		return f.Toast.Name + " toast, " + f.Char.Name
	case f.Char.Name != "none":
		return f.Char.Name
	case f.Toast.Name != "none":
		return f.Toast.Name + " toast"
	}
	return "raw"
}

// Effect is the finish's effect. A char over a toast adds most of its own change on top
// of the toast's rather than multiplying it, since it burns away part of the toasted
// layer as it forms.
func (f Finish) Effect() Effect {
	t, c := f.Toast.Effect, f.Char.Effect
	add := func(a, b float64) float64 { return a + 0.6*(b-1) }
	most := func(a, b float64) float64 {
		if a > b {
			return a
		}
		return b
	}
	return Effect{
		Vanillin: add(t.Vanillin, c.Vanillin),
		Lactone:  t.Lactone * c.Lactone,
		Tannin:   t.Tannin * c.Tannin,
		Colour:   add(t.Colour, c.Colour),
		Sweet:    add(t.Sweet, c.Sweet),
		Smoke:    most(t.Smoke, c.Smoke),
		Filter:   c.Filter,
	}
}
