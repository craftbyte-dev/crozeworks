package blend_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/blend"
	"github.com/craftbyte-dev/crozeworks/strength"
)

func near(t *testing.T, got, want, tol float64, what string) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("%s: got %v, want %v (within %v)", what, got, want, tol)
	}
}

func TestVatConservesAlcohol(t *testing.T) {
	parts := []blend.Part{
		{Name: "butt", Litres: 409, Strength: 0.601, Age: 5500},
		{Name: "hogshead", Litres: 230, Strength: 0.619, Age: 4600},
		{Name: "barrel", Litres: 178, Strength: 0.62, Age: 3600},
	}
	r, err := blend.Vat(parts)
	if err != nil {
		t.Fatal(err)
	}
	near(t, r.Alcohol, 409*0.601+230*0.619+178*0.62, 1e-9, "alcohol")
	near(t, r.Youngest, 3600, 0, "the youngest sets the age")
	if r.MeanAge <= 3600 || r.MeanAge >= 5500 {
		t.Fatalf("mean age %v", r.MeanAge)
	}
	// similar strengths barely shrink
	if r.Shrink < 0 || r.Shrink > 0.5 {
		t.Fatalf("shrink %v", r.Shrink)
	}
	near(t, r.Litres, 817-r.Shrink, 1e-9, "litres")
}

func TestVatOfUnlikeStrengthsShrinks(t *testing.T) {
	r, err := blend.Vat([]blend.Part{{Name: "spirit", Litres: 100, Strength: 0.9}, {Name: "water", Litres: 100}})
	if err != nil {
		t.Fatal(err)
	}
	if r.Shrink < 2 {
		t.Fatalf("spirit and water shrink by litres: %v", r.Shrink)
	}
	if r.Strength <= 0.45 {
		t.Fatalf("the shrink lifts the strength over the plain mean: %v", r.Strength)
	}
	near(t, r.Alcohol, 90, 1e-9, "alcohol")
}

func TestVatMistakes(t *testing.T) {
	cases := []struct {
		parts []blend.Part
		want  string
	}{
		{nil, "at least one part"},
		{[]blend.Part{{Name: "a"}}, "a has no spirit"},
		{[]blend.Part{{Name: "a", Litres: 1, Strength: 1.2}}, "strength"},
		{[]blend.Part{{Name: "a", Litres: 1, Strength: 0.5, Age: -1}}, "negative age"},
	}
	for _, c := range cases {
		if _, err := blend.Vat(c.parts); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%+v: got %v", c.parts, err)
		}
	}
	r, err := blend.Vat([]blend.Part{{Name: "water", Litres: 10, Age: 30}})
	if err != nil || r.MeanAge != 30 {
		t.Fatalf("water alone %+v %v", r, err)
	}
}

func TestShare(t *testing.T) {
	share, err := blend.Share(0.7, 0.4, 0.55)
	if err != nil {
		t.Fatal(err)
	}
	got := strength.FromStrength(share, 0.7).Add(strength.FromStrength(1-share, 0.4)).Strength()
	near(t, got, 0.55, 1e-9, "the mix hits the target")
	// contraction means a little less of the strong spirit than the plain half
	if share >= 0.5 || share < 0.45 {
		t.Fatalf("share %v", share)
	}
	rev, _ := blend.Share(0.4, 0.7, 0.55)
	near(t, rev, 1-share, 1e-9, "either way round")
	if s, _ := blend.Share(0.6, 0.6, 0.6); s != 1 {
		t.Fatal("same strengths")
	}
	if _, err := blend.Share(0.6, 0.5, 0.7); err == nil || !strings.Contains(err.Error(), "cannot make") {
		t.Fatalf("got %v", err)
	}
}
