// Package warehouse reads the file that describes a bonded warehouse and the casks in it.
//
// The file is JSON: the warehouse's name, its climate and kind, and a list of casks, each
// with its size, when and how strong it was filled, its oak and where it lies. Every
// quantity carries its unit, as "245 l" or "63.5%", so a file can be kept in whatever a
// warehouse keeps its books in.
package warehouse

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/craftbyte-dev/crozeworks/cask"
	"github.com/craftbyte-dev/crozeworks/climate"
	"github.com/craftbyte-dev/crozeworks/strength"
	"github.com/craftbyte-dev/crozeworks/units"
	"github.com/craftbyte-dev/crozeworks/wood"
)

// DateLayout is how dates are written in a warehouse file.
const DateLayout = "2006-01-02"

// Tolerance is how far over a standard size's typical volume a cask may be filled or
// gauged: no two coopers make a barrel alike, and one filled to 53 US gallons holds a
// litre more than the catalogue's.
const Tolerance = 0.03

// File is a warehouse and its casks.
type File struct {
	Name    string
	Units   units.System
	Climate climate.Year
	Store   climate.Store
	Floors  int
	Casks   []Cask
}

// Cask is one cask in the warehouse.
type Cask struct {
	ID       string
	Type     cask.Entry
	Filled   time.Time
	Strength float64 // by volume at 20 C, when filled
	Volume   float64 // litres filled
	Oak      wood.Species
	Finish   wood.Finish
	Fill     int
	Seasons  string
	Spirit   string
	At       Position
	Gauges   []Gauge
	Samples  []Sample
	Moves    []Move
}

type rawFile struct {
	Name    string    `json:"name"`
	Units   string    `json:"units"`
	Climate string    `json:"climate"`
	Store   string    `json:"store"`
	Floors  int       `json:"floors"`
	Casks   []rawCask `json:"casks"`
}

type rawCask struct {
	ID       string      `json:"id"`
	Type     string      `json:"type"`
	Filled   string      `json:"filled"`
	Strength string      `json:"strength"`
	Volume   string      `json:"volume"`
	Oak      string      `json:"oak"`
	Finish   string      `json:"finish"`
	Fill     int         `json:"fill"`
	Seasons  string      `json:"seasons"`
	Spirit   string      `json:"spirit"`
	At       *rawAt      `json:"at"`
	Gauges   []rawGauge  `json:"gauges"`
	Samples  []rawSample `json:"samples"`
	Moves    []rawMove   `json:"moves"`
}

// Load reads a warehouse file from a path.
func Load(path string) (File, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return File{}, fmt.Errorf("could not read %s: %w", path, err)
	}
	f, err := Parse(bytes.NewReader(raw))
	if err != nil {
		return File{}, fmt.Errorf("%s: %w", path, err)
	}
	return f, nil
}

// Parse reads a warehouse file. Unknown fields are refused, since a misspelt field would
// otherwise be ignored and its value silently lost.
func Parse(r io.Reader) (File, error) {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	var raw rawFile
	if err := dec.Decode(&raw); err != nil {
		return File{}, readError(err)
	}
	if dec.More() {
		return File{}, errors.New("there is more after the warehouse's closing brace")
	}
	return raw.convert()
}

// readError makes a JSON error readable.
func readError(err error) error {
	var syn *json.SyntaxError
	var typ *json.UnmarshalTypeError
	switch {
	case errors.As(err, &syn):
		return fmt.Errorf("not JSON at byte %d: %v", syn.Offset, err)
	case errors.As(err, &typ):
		return fmt.Errorf("%s should be a %v, not a %s", typ.Field, typ.Type, typ.Value)
	case errors.Is(err, io.EOF):
		return errors.New("the file is empty")
	}
	return fmt.Errorf("%v", strings.TrimPrefix(err.Error(), "json: "))
}

func (raw rawFile) convert() (File, error) {
	var f File
	var err error
	f.Name = strings.TrimSpace(raw.Name)
	if f.Name == "" {
		return f, errors.New("the warehouse needs a name")
	}
	if f.Units, err = units.SystemNamed(raw.Units); err != nil {
		return f, err
	}
	climateName := raw.Climate
	if climateName == "" {
		climateName = "speyside"
	}
	if f.Climate, err = climate.Named(climateName); err != nil {
		return f, err
	}
	storeName := raw.Store
	if storeName == "" {
		storeName = "dunnage"
	}
	if f.Store, err = climate.StoreNamed(storeName); err != nil {
		return f, err
	}
	f.Floors = raw.Floors
	if f.Floors == 0 {
		f.Floors = f.Store.Floors
	}
	if f.Floors < 1 || f.Floors > 12 {
		return f, fmt.Errorf("a warehouse of %d floors: give 1 to 12", f.Floors)
	}
	seen := map[string]bool{}
	places := map[Position]string{}
	for i, rc := range raw.Casks {
		c, err := rc.convert()
		if err != nil {
			name := rc.ID
			if name == "" {
				name = fmt.Sprintf("number %d", i+1)
			}
			return f, fmt.Errorf("cask %s: %w", name, err)
		}
		if seen[c.ID] {
			return f, fmt.Errorf("cask %s is listed twice", c.ID)
		}
		seen[c.ID] = true
		if c.At.Placed() {
			for _, m := range c.Moves {
				if m.From.Floor >= f.Floors {
					return f, fmt.Errorf("cask %s was moved from floor %d of a warehouse of %d floors",
						c.ID, m.From.Floor, f.Floors)
				}
			}
			if c.At.Floor >= f.Floors {
				return f, fmt.Errorf("cask %s is on floor %d of a warehouse of %d floors (the ground is 0)",
					c.ID, c.At.Floor, f.Floors)
			}
			if other, ok := places[c.At]; ok {
				return f, fmt.Errorf("casks %s and %s are both at %s", other, c.ID, c.At)
			}
			places[c.At] = c.ID
		}
		f.Casks = append(f.Casks, c)
	}
	return f, nil
}

func (rc rawCask) convert() (Cask, error) {
	var c Cask
	var err error
	c.ID = strings.TrimSpace(rc.ID)
	if c.ID == "" {
		return c, errors.New("needs an id")
	}
	if c.Type, err = cask.Named(rc.Type); err != nil {
		return c, err
	}
	if rc.Filled == "" {
		return c, errors.New("needs the date it was filled")
	}
	if c.Filled, err = time.Parse(DateLayout, rc.Filled); err != nil {
		return c, fmt.Errorf("filled %q is not a date written 2014-03-12", rc.Filled)
	}
	if rc.Strength == "" {
		return c, errors.New("needs the strength it was filled at")
	}
	if c.Strength, err = strength.Parse(rc.Strength); err != nil {
		return c, err
	}
	if rc.Volume == "" {
		c.Volume = c.Type.Volume() * 0.99
	} else if c.Volume, err = units.Positive(rc.Volume, units.Volume); err != nil {
		return c, err
	}
	if c.Volume > c.Type.Volume()*(1+Tolerance) {
		return c, fmt.Errorf("%.1f litres does not fit a %s of %.1f", c.Volume, c.Type.Name, c.Type.Volume())
	}
	oak := rc.Oak
	if oak == "" {
		oak = c.Type.Wood
	}
	if c.Oak, err = wood.Named(oak); err != nil {
		return c, err
	}
	finish := rc.Finish
	if finish == "" {
		finish = "medium"
		if c.Oak.Name == "american white" {
			finish = "char 3"
		}
	}
	if c.Finish, err = wood.ParseFinish(finish); err != nil {
		return c, err
	}
	c.Fill = rc.Fill
	if c.Fill == 0 {
		c.Fill = 1
	}
	if c.Fill < 1 || c.Fill > 9 {
		return c, fmt.Errorf("fill %d: a cask is filled from 1 to about 5 times", c.Fill)
	}
	c.Seasons = strings.ToLower(strings.TrimSpace(rc.Seasons))
	if c.Seasons == "" {
		c.Seasons = "none"
	}
	if c.Fill == 1 && c.Seasons != "none" {
		return c, fmt.Errorf("a first fill cannot have held %s before", c.Seasons)
	}
	c.Spirit = strings.TrimSpace(rc.Spirit)
	if rc.At != nil {
		if c.At, err = rc.At.convert(); err != nil {
			return c, err
		}
	}
	for i, rg := range rc.Gauges {
		g, err := rg.convert(c)
		if err != nil {
			return c, fmt.Errorf("gauge %d: %w", i+1, err)
		}
		if n := len(c.Gauges); n > 0 && !g.Date.After(c.Gauges[n-1].Date) {
			return c, fmt.Errorf("gauge %d on %s is not after the one before it", i+1, g.Date.Format(DateLayout))
		}
		c.Gauges = append(c.Gauges, g)
	}
	for i, rs := range rc.Samples {
		s, err := rs.convert(c)
		if err != nil {
			return c, fmt.Errorf("sample %d: %w", i+1, err)
		}
		if n := len(c.Samples); n > 0 && s.Date.Before(c.Samples[n-1].Date) {
			return c, fmt.Errorf("sample %d on %s is before the one listed above it", i+1, s.Date.Format(DateLayout))
		}
		c.Samples = append(c.Samples, s)
	}
	for i, rm := range rc.Moves {
		m, err := rm.convert(c)
		if err != nil {
			return c, fmt.Errorf("move %d: %w", i+1, err)
		}
		if n := len(c.Moves); n > 0 && !m.Date.After(c.Moves[n-1].Date) {
			return c, fmt.Errorf("move %d on %s is not after the one before it", i+1, m.Date.Format(DateLayout))
		}
		c.Moves = append(c.Moves, m)
	}
	if len(c.Moves) > 0 && !c.At.Placed() {
		return c, errors.New("a cask that has been moved needs the place it lies now")
	}
	return c, nil
}

// Age is how long a cask has been filled on a date, days.
func (c Cask) Age(on time.Time) float64 { return on.Sub(c.Filled).Hours() / 24 }
