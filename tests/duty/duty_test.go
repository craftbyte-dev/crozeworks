package duty_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/duty"
	"github.com/craftbyte-dev/crozeworks/units"
)

func near(t *testing.T, got, want, tol float64, what string) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("%s: got %v, want %v (within %v)", what, got, want, tol)
	}
}

func TestBasis(t *testing.T) {
	for in, want := range map[string]duty.Basis{"LPA": duty.LPA, "pure alcohol": duty.LPA, "pg": duty.ProofGallon,
		" Proof Gallons ": duty.ProofGallon} {
		got, err := duty.BasisNamed(in)
		if err != nil || got != want {
			t.Fatalf("%q: %v %v", in, got, err)
		}
	}
	if _, err := duty.BasisNamed("bottle"); err == nil {
		t.Fatal("bottle accepted")
	}
	near(t, duty.LPA.Amount(200, 0.6), 120, 1e-9, "lpa")
	near(t, duty.ProofGallon.Amount(53*units.USGallon, 0.625), 66.25, 1e-9, "pg")
	if duty.LPA.String() != "litre of pure alcohol" || duty.ProofGallon.String() != "proof gallon" ||
		duty.LPA.Plural() != "litres of pure alcohol" || duty.ProofGallon.Plural() != "proof gallons" {
		t.Fatal("names")
	}
}

func TestPresets(t *testing.T) {
	s, err := duty.Named("US-Federal")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	if s.Basis != duty.ProofGallon || s.Currency != "USD" || len(s.Tiers) != 3 {
		t.Fatalf("got %+v", s)
	}
	_, err = duty.Named("moon")
	if err == nil || !strings.Contains(err.Error(), "us-federal, us-federal-flat") {
		t.Fatalf("got %v", err)
	}
}

func TestDueAcrossTiers(t *testing.T) {
	s, _ := duty.Named("us-federal")
	total, parts, err := s.Due(1000, 0)
	if err != nil {
		t.Fatal(err)
	}
	near(t, total, 2700, 1e-9, "all in the first tier")
	if len(parts) != 1 {
		t.Fatalf("parts %v", parts)
	}
	total, parts, _ = s.Due(1000, 99500)
	near(t, total, 500*2.70+500*13.34, 1e-9, "straddles the first tier")
	if len(parts) != 2 || parts[1].Tier != 2 || parts[1].Amount != 500 {
		t.Fatalf("parts %v", parts)
	}
	total, _, _ = s.Due(1000, 30000000)
	near(t, total, 13500, 1e-9, "past every limit")
	total, parts, _ = s.Due(0, 0)
	if total != 0 || len(parts) != 0 {
		t.Fatal("nothing released")
	}
	if _, _, err := s.Due(-1, 0); err == nil {
		t.Fatal("negative accepted")
	}
}

func TestFlatAndSpirit(t *testing.T) {
	s, err := duty.Flat(32.79, duty.LPA, "GBP")
	if err != nil {
		t.Fatal(err)
	}
	d, err := s.Spirit(70, 0.4, 0)
	if err != nil {
		t.Fatal(err)
	}
	near(t, d, 28*32.79, 1e-9, "a hundred bottles of 70 cl at 40%")
	for _, r := range []float64{0, -1, math.Inf(1), math.NaN()} {
		if _, err := duty.Flat(r, duty.LPA, "GBP"); err == nil {
			t.Fatalf("rate %v accepted", r)
		}
	}
}

func TestValidate(t *testing.T) {
	cases := []struct {
		s    duty.Scheme
		want string
	}{
		{duty.Scheme{}, "needs a rate"},
		{duty.Scheme{Tiers: []duty.Tier{{Upto: 10, Rate: 1}, {Upto: 5, Rate: 2}, {Rate: 3}}}, "tier 2 must run past 10"},
		{duty.Scheme{Tiers: []duty.Tier{{Upto: 10, Rate: 1}}}, "without limit"},
		{duty.Scheme{Tiers: []duty.Tier{{Rate: math.NaN()}}}, "no rate"},
	}
	for _, c := range cases {
		if err := c.s.Validate(); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%+v: got %v", c.s, err)
		}
		if _, _, err := c.s.Due(1, 0); err == nil {
			t.Fatal("due on a bad scheme")
		}
	}
}
