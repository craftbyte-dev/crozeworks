package mature

import (
	"fmt"
	"sort"
	"strings"

	"github.com/craftbyte-dev/crozeworks/wood"
)

// Treatment is work done to a tired cask to wake its oak again.
//
// Recharring burns a fresh char into the old one and reaches a little sound wood behind
// it. Shaving takes the spent inner face off back to wood the spirit never reached, then
// the cask is toasted and charred like a new one: the cooper's shave, toast and rechar,
// which brings a cask most of the way back. Either burns away what the cask held before.
type Treatment struct {
	Name     string
	Restores float64 // share of the lost activity brought back
	Shaves   float64 // metres taken off the inside of the staves
	Finish   string  // the toast and char it leaves
	Burns    float64 // share of the previous contents burnt away
}

var treatments = []Treatment{
	{Name: "rechar", Restores: 0.35, Finish: "char 3", Burns: 0.7},
	{Name: "str", Restores: 0.65, Shaves: 0.004, Finish: "medium, char 3", Burns: 1},
	{Name: "toast", Restores: 0.25, Finish: "medium plus", Burns: 0.5},
}

// TreatmentNamed finds a treatment: rechar, str (shave, toast and rechar) or toast.
func TreatmentNamed(name string) (Treatment, error) {
	n := strings.ToLower(strings.TrimSpace(name))
	if n == "shave" || n == "shave toast rechar" || n == "shave, toast and rechar" {
		n = "str"
	}
	for _, t := range treatments {
		if t.Name == n {
			return t, nil
		}
	}
	names := make([]string, len(treatments))
	for i, t := range treatments {
		names[i] = t.Name
	}
	sort.Strings(names)
	return Treatment{}, fmt.Errorf("no treatment %q (%s)", name, strings.Join(names, ", "))
}

// Treat gives the wood a treatment: a new finish, part of its activity back, and less of
// what it held before.
func (w Wood) Treat(t Treatment) (Wood, error) {
	f, err := wood.ParseFinish(t.Finish)
	if err != nil {
		return w, err
	}
	w.Finish = f
	w.Restored += t.Restores * (1 - w.Restored)
	w.Burnt += t.Burns * (1 - w.Burnt)
	return w, nil
}

// Activity is the share of a new cask's activity the wood has, after its fills and any
// treatment.
func (w Wood) Activity() float64 {
	d := Depletion(w.Fill)
	return d + w.Restored*(1-d)
}
