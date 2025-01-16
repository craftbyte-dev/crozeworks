package strength_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/strength"
)

func near(t *testing.T, got, want, tol float64, what string) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("%s: got %v, want %v (within %v)", what, got, want, tol)
	}
}

func TestParseReadsEveryScale(t *testing.T) {
	cases := map[string]float64{
		"63.5%":             0.635,
		"63.5 % abv":        0.635,
		"40% vol":           0.40,
		"125 proof":         0.625,
		"125 US proof":      0.625,
		"100 uk proof":      0.5715,
		"175 uk proof":      1.000125,
		"11 o.p.":           1.11 * 0.5715,
		"30 u.p.":           0.70 * 0.5715,
		"57.15 percent":     0.5715,
		" 46 %ABV ":         0.46,
		"80  british proof": 0.4572,
	}
	for text, want := range cases {
		if want > 1 {
			if _, err := strength.Parse(text); err == nil {
				t.Fatalf("%q is over 100 percent and passed", text)
			}
			continue
		}
		got, err := strength.Parse(text)
		if err != nil {
			t.Fatalf("%q: %v", text, err)
		}
		near(t, got, want, 1e-9, text)
	}
}

func TestParseExplainsMistakes(t *testing.T) {
	cases := map[string]string{
		"strong":    "does not start with a number",
		"63.5":      "needs a scale",
		"63.5 brix": `"brix" is not a scale (%, proof`,
		"210 proof": "between 0 and 100 percent",
		"120 u.p.":  "between 0 and 100 percent",
	}
	for text, want := range cases {
		_, err := strength.Parse(text)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%q: want %q, got %v", text, want, err)
		}
	}
}

func TestProofScalesAgree(t *testing.T) {
	for _, abv := range []float64{0, 0.4, 0.5715, 0.625, 0.95} {
		near(t, strength.FromUSProof(strength.USProof(abv)), abv, 1e-12, "us")
		near(t, strength.FromUKProof(strength.UKProofDegrees(abv)), abv, 1e-12, "uk")
	}
	// the classic rule of thumb: US proof is about 8/7 of British proof
	near(t, strength.USProof(0.5)/strength.UKProofDegrees(0.5), 1.143, 0.001, "ratio")
}

func TestOverProof(t *testing.T) {
	cases := map[float64]string{0.5715: "proof", 0.6858: "20.0 o.p.", 0.4: "30.0 u.p.", 0.5716: "proof"}
	for abv, want := range cases {
		if got := strength.OverProof(abv); got != want {
			t.Fatalf("OverProof(%v) = %q, want %q", abv, got, want)
		}
	}
}

func TestAlcoholAndProofGallons(t *testing.T) {
	near(t, strength.Alcohol(200, 0.635), 127, 1e-9, "lpa")
	// a 53 gallon barrel at 125 proof holds 66.25 proof gallons
	near(t, strength.ProofGallons(53, 0.625), 66.25, 1e-9, "pg")
}

func TestWriteOnEachScale(t *testing.T) {
	cases := map[strength.Scale]string{
		strength.ABV: "63.5%", "": "63.5%", strength.US: "127.0 us proof",
		strength.UK: "111.1 uk proof", strength.Degrees: "11.1 o.p.",
	}
	for scale, want := range cases {
		got, err := strength.Write(0.635, scale)
		if err != nil || got != want {
			t.Fatalf("Write(%q) = %q, %v; want %q", scale, got, err, want)
		}
	}
	if _, err := strength.Write(0.6, "brix"); err == nil {
		t.Fatal("unknown scale accepted")
	}
	if strength.Percent(-0.00001) != "0.0%" {
		t.Fatal("minus zero written")
	}
}
