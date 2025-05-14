package cli

// Readers for the values options take, shared by the commands.

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/crozeworks/blend"
	"github.com/craftbyte-dev/crozeworks/strength"
	"github.com/craftbyte-dev/crozeworks/units"
	"github.com/craftbyte-dev/crozeworks/wood"
)

// opt is a quantity option to read: its name for messages, the text given, and where the
// value goes.
type opt struct {
	name string
	text string
	into *float64
}

// readOpts reads quantity options of a kind. Empty options are left as they are when
// skipEmpty is set. A positive option must be more than zero; any other must not be
// negative.
func readOpts(kind units.Kind, positive, skipEmpty bool, opts ...opt) error {
	for _, o := range opts {
		if o.text == "" && skipEmpty {
			continue
		}
		if positive {
			v, err := units.Positive(o.text, kind)
			if err != nil {
				return usagef("%s: %v", o.name, err)
			}
			*o.into = v
			continue
		}
		v, err := units.Parse(o.text, kind)
		if err != nil || v < 0 {
			return usagef("%s: give a %v of zero or more", o.name, kind)
		}
		*o.into = v
	}
	return nil
}

// readStrength reads a true strength, or an apparent one corrected for its temperature.
// It returns zero when neither is given, and how far an apparent reading was out.
func readStrength(trueText, apparentText, tempText string) (abv, offset float64, err error) {
	switch {
	case trueText != "" && apparentText != "":
		return 0, 0, usagef("give --strength or --apparent, not both")
	case trueText != "":
		if tempText != "" {
			return 0, 0, usagef("--temperature goes with --apparent; --strength is already at 20 C")
		}
		abv, err = strength.Parse(trueText)
		if err != nil {
			return 0, 0, usagef("--strength: %v", err)
		}
		return abv, 0, nil
	case apparentText != "":
		if tempText == "" {
			return 0, 0, usagef("--apparent needs the --temperature it was read at")
		}
		r := strength.Reading{}
		if r.Apparent, err = strength.Parse(apparentText); err != nil {
			return 0, 0, usagef("--apparent: %v", err)
		}
		if r.Temperature, err = units.Parse(tempText, units.Temperature); err != nil {
			return 0, 0, usagef("--temperature: %v", err)
		}
		return r.Correct()
	case tempText != "":
		return 0, 0, usagef("--temperature goes with --apparent")
	}
	return 0, 0, nil
}

// signed writes a number with its sign, never as -0.
func signed(v float64, decimals int) string {
	s := number(v, decimals)
	if s[0] != '-' && number(0, decimals) != s {
		s = "+" + s
	}
	return s
}

// fraction reads a share written as 1/3, 0.33 or 33%.
func fraction(text string) (float64, error) {
	t := strings.TrimSpace(text)
	if a, b, ok := strings.Cut(t, "/"); ok {
		n, err1 := strconv.ParseFloat(strings.TrimSpace(a), 64)
		d, err2 := strconv.ParseFloat(strings.TrimSpace(b), 64)
		if err1 != nil || err2 != nil || d == 0 {
			return 0, fmt.Errorf("%q is not a fraction", text)
		}
		return n / d, nil
	}
	if p, ok := strings.CutSuffix(t, "%"); ok {
		v, err := strconv.ParseFloat(strings.TrimSpace(p), 64)
		if err != nil {
			return 0, fmt.Errorf("%q is not a percentage", text)
		}
		return v / 100, nil
	}
	v, err := strconv.ParseFloat(t, 64)
	if err != nil {
		return 0, fmt.Errorf("%q is not a share: write 1/3, 0.33 or 33%%", text)
	}
	return v, nil
}

// listFlag gathers a flag given more than once.
type listFlag []string

func (l *listFlag) String() string     { return strings.Join(*l, "; ") }
func (l *listFlag) Set(v string) error { *l = append(*l, v); return nil }

// parsePart reads "name, volume, strength[, age]".
func parsePart(text string) (blend.Part, error) {
	fields := strings.Split(text, ",")
	if len(fields) < 3 || len(fields) > 4 {
		return blend.Part{}, fmt.Errorf("%q should be a name, a volume, a strength and maybe an age", text)
	}
	for i := range fields {
		fields[i] = strings.TrimSpace(fields[i])
	}
	p := blend.Part{Name: fields[0]}
	var err error
	if p.Litres, err = units.Positive(fields[1], units.Volume); err != nil {
		return p, err
	}
	if p.Strength, err = strength.Parse(fields[2]); err != nil {
		return p, err
	}
	if len(fields) == 4 {
		if p.Age, err = units.Parse(fields[3], units.Duration); err != nil {
			return p, err
		}
	}
	return p, nil
}

// parseBlank reads a blank written width by thickness by length, as "90x32x950 mm".
func parseBlank(text string) (wood.Blank, error) {
	t := strings.TrimSpace(text)
	parts := strings.Split(t, "x")
	if len(parts) != 3 {
		return wood.Blank{}, fmt.Errorf("%q should be width by thickness by length, such as 90x32x950 mm", text)
	}
	vals, err := parseList(strings.Join(parts, ","), units.Length)
	if err != nil {
		return wood.Blank{}, err
	}
	return wood.Blank{Width: vals[0], Thickness: vals[1], Length: vals[2]}, nil
}

// parseList reads a list of quantities split by commas, where a unit written once at the
// end serves every bare number: "62, 70, 55 mm" or "2.5in, 60mm".
func parseList(text string, kind units.Kind) ([]float64, error) {
	parts := strings.Split(text, ",")
	last := strings.TrimSpace(parts[len(parts)-1])
	unit := strings.TrimLeft(last, "0123456789.+-eE ")
	var out []float64
	for i, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			return nil, fmt.Errorf("item %d of the list is empty", i+1)
		}
		if _, err := strconv.ParseFloat(p, 64); err == nil && unit != "" {
			p += " " + unit
		}
		v, err := units.Positive(p, kind)
		if err != nil {
			return nil, fmt.Errorf("item %d: %v", i+1, err)
		}
		out = append(out, v)
	}
	return out, nil
}

// splitTrim splits a list on commas and trims each item.
func splitTrim(text string) []string {
	parts := strings.Split(text, ",")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

// joinCSV joins cells with commas; the cells written here never hold one.
func joinCSV(cells []string) string { return strings.Join(cells, ",") }
