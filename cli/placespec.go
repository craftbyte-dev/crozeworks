package cli

import (
	"flag"
	"strconv"
	"strings"
	"time"

	"github.com/craftbyte-dev/crozeworks/climate"
	"github.com/craftbyte-dev/crozeworks/mature"
)

// placeSpec is how a command is told where a cask lies.
type placeSpec struct {
	climate, store, month *string
	floor                 *int
}

func placeFlags(fs *flag.FlagSet) placeSpec {
	return placeSpec{
		climate: fs.String("climate", "speyside", "the climate: "+strings.Join(climateNames(), ", ")),
		store:   fs.String("store", "dunnage", "dunnage, racked, palletised, rickhouse or solera"),
		floor:   fs.Int("floor", 0, "the floor the cask lies on, the ground floor being 0"),
		month:   fs.String("month", "march", "the month the cask was filled"),
	}
}

func climateNames() []string {
	var out []string
	for _, y := range climate.Presets() {
		out = append(out, y.Name)
	}
	return out
}

// resolve works out the place the options describe.
func (s placeSpec) resolve() (mature.Place, error) {
	y, err := climate.Named(*s.climate)
	if err != nil {
		return mature.Place{}, usagef("--climate: %v", err)
	}
	st, err := climate.StoreNamed(*s.store)
	if err != nil {
		return mature.Place{}, usagef("--store: %v", err)
	}
	m, err := monthNamed(*s.month)
	if err != nil {
		return mature.Place{}, usagef("--month: %v", err)
	}
	p := mature.Place{Year: y, Store: st, Floor: *s.floor, Start: float64(m-1) * 365.25 / 12}
	if err := p.Validate(); err != nil {
		return p, usagef("--floor: %v", err)
	}
	return p, nil
}

// monthNamed reads a month by name, by its first three letters, or by number.
func monthNamed(text string) (time.Month, error) {
	t := strings.ToLower(strings.TrimSpace(text))
	for m := time.January; m <= time.December; m++ {
		name := strings.ToLower(m.String())
		if t == name || t == name[:3] {
			return m, nil
		}
	}
	if n, err := strconv.Atoi(t); err == nil && n >= 1 && n <= 12 {
		return time.Month(n), nil
	}
	return 0, usagef("%q is not a month", text)
}
