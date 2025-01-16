// Package strength reads and converts the strength of a spirit and the alcohol it holds.
//
// Strength is held as alcohol by volume at 20 C, a fraction from 0 to 1. The old scales
// are read and written too: US proof is twice the percentage, and British proof spirit was
// the weakest that would still let gunpowder soaked in it burn, fixed by Sikes in 1816 at
// 57.15 percent by volume, so a British proof degree is 4/7 of a percent. Strengths over
// that were written as degrees over proof (o.p.) and under it as degrees under (u.p.).
package strength

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// UKProof is the strength of British proof spirit, by volume.
const UKProof = 0.5715

// FromUSProof converts US proof to a strength by volume.
func FromUSProof(proof float64) float64 { return proof / 200 }

// USProof converts a strength by volume to US proof.
func USProof(abv float64) float64 { return abv * 200 }

// FromUKProof converts British proof degrees, 100 being proof spirit, to a strength.
func FromUKProof(degrees float64) float64 { return degrees / 100 * UKProof }

// UKProofDegrees converts a strength by volume to British proof degrees.
func UKProofDegrees(abv float64) float64 { return abv / UKProof * 100 }

// OverProof writes a strength the old British way: degrees over or under proof.
func OverProof(abv float64) string {
	d := UKProofDegrees(abv) - 100
	switch {
	case math.Abs(d) < 0.05:
		return "proof"
	case d > 0:
		return strconv.FormatFloat(d, 'f', 1, 64) + " o.p."
	}
	return strconv.FormatFloat(-d, 'f', 1, 64) + " u.p."
}

var (
	numberRE = regexp.MustCompile(`^([-+]?(\d+(\.\d*)?|\.\d+))\s*(.*)$`)
	spaces   = regexp.MustCompile(`\s+`)
)

// Parse reads a strength such as "63.5%", "63.5% abv", "127 proof", "127 us proof",
// "111 uk proof", "11 o.p." or "30 u.p." and returns it by volume. A bare "proof" means US
// proof, as on an American label.
func Parse(text string) (float64, error) {
	s := strings.ToLower(strings.TrimSpace(text))
	m := numberRE.FindStringSubmatch(s)
	if m == nil {
		return 0, fmt.Errorf("%q is not a strength: it does not start with a number", text)
	}
	v, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return 0, fmt.Errorf("%q is not a strength: %v", text, err)
	}
	unit := spaces.ReplaceAllString(strings.TrimSpace(m[4]), " ")
	var abv float64
	switch unit {
	case "%", "% abv", "%abv", "abv", "% vol", "%vol", "percent":
		abv = v / 100
	case "proof", "us proof", "°proof":
		abv = FromUSProof(v)
	case "uk proof", "british proof", "° proof uk", "sikes":
		abv = FromUKProof(v)
	case "o.p.", "op", "over proof":
		abv = FromUKProof(100 + v)
	case "u.p.", "up", "under proof":
		abv = FromUKProof(100 - v)
	case "":
		return 0, fmt.Errorf("%q needs a scale: write %% abv, us proof or uk proof", text)
	default:
		return 0, fmt.Errorf("%q is not a strength: %q is not a scale (%%, proof, uk proof, o.p. or u.p.)", text, unit)
	}
	if abv < 0 || abv > 1 || math.IsNaN(abv) {
		return 0, fmt.Errorf("%q is not a strength between 0 and 100 percent", text)
	}
	return abv, nil
}

// Percent writes a strength by volume as a percentage to one decimal.
func Percent(abv float64) string {
	s := strconv.FormatFloat(abv*100, 'f', 1, 64)
	if s == "-0.0" {
		s = "0.0"
	}
	return s + "%"
}

// Alcohol is the volume of pure alcohol in a volume of spirit at a strength, in the
// volume's own unit: litres of pure alcohol (LPA) for litres.
func Alcohol(volume, abv float64) float64 { return volume * abv }

// ProofGallons is the US measure of alcohol: a gallon of spirit at 100 proof is one, and
// the volume is in US gallons.
func ProofGallons(gallons, abv float64) float64 { return gallons * USProof(abv) / 100 }

// Scale names a way of writing strength.
type Scale string

const (
	ABV     Scale = "abv"
	US      Scale = "us"
	UK      Scale = "uk"
	Degrees Scale = "op"
)

// Write writes a strength on a scale.
func Write(abv float64, scale Scale) (string, error) {
	switch scale {
	case ABV, "":
		return Percent(abv), nil
	case US:
		return strconv.FormatFloat(USProof(abv), 'f', 1, 64) + " us proof", nil
	case UK:
		return strconv.FormatFloat(UKProofDegrees(abv), 'f', 1, 64) + " uk proof", nil
	case Degrees:
		return OverProof(abv), nil
	}
	return "", fmt.Errorf("no strength scale %q: use abv, us, uk or op", scale)
}
