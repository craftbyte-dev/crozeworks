package label_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/label"
)

func near(t *testing.T, got, want, tol float64, what string) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("%s: got %v, want %v (within %v)", what, got, want, tol)
	}
}

func TestStrength(t *testing.T) {
	cases := []struct {
		declared, measured float64
		ok                 bool
	}{{0.46, 0.4625, true}, {0.46, 0.463, true}, {0.46, 0.4635, false}, {0.40, 0.397, true}, {0.40, 0.3965, false}}
	for _, c := range cases {
		ok, off := label.Strength(c.declared, c.measured)
		if ok != c.ok {
			t.Fatalf("%v declared, %v measured: %v (off %v)", c.declared, c.measured, ok, off)
		}
	}
	near(t, label.Declare(0.46249), 0.462, 1e-12, "declare")
	near(t, label.Declare(0.4625), 0.463, 1e-9, "declare rounds half up")
}

func TestTNE(t *testing.T) {
	cases := map[float64]float64{0.05: 0.0045, 0.02: 0.0018, 0.1: 0.0045, 0.2: 0.009, 0.35: 0.0105, 0.5: 0.015,
		0.7: 0.015, 0.75: 0.015, 1: 0.015, 1.5: 0.0225, 4.5: 0.0675}
	for nominal, want := range cases {
		got, err := label.TNE(nominal)
		if err != nil {
			t.Fatal(err)
		}
		near(t, got, want, 1e-12, "tne")
	}
	for _, bad := range []float64{0.001, 20} {
		if _, err := label.TNE(bad); err == nil || !strings.Contains(err.Error(), "outside the table") {
			t.Fatalf("%v: got %v", bad, err)
		}
	}
}

func TestFills(t *testing.T) {
	good := []float64{0.701, 0.699, 0.703, 0.700, 0.702, 0.698, 0.704, 0.700}
	b, err := label.Fills(0.7, good)
	if err != nil {
		t.Fatal(err)
	}
	if !b.Passes() || b.Short != 0 || b.Count != 8 {
		t.Fatalf("got %+v", b)
	}
	low := []float64{0.699, 0.698, 0.699, 0.700}
	b, _ = label.Fills(0.7, low)
	if b.Passes() {
		t.Fatal("a batch under its declared volume on average fails")
	}
	short := append(append([]float64{}, good...), 0.68)
	b, _ = label.Fills(0.7, short)
	if b.Passes() || b.Short != 1 || b.Bad != 0 {
		t.Fatalf("one bottle in nine short fails: %+v", b)
	}
	bad := append(append([]float64{}, good...), 0.66)
	b, _ = label.Fills(0.7, bad)
	if b.Bad != 1 || b.Passes() {
		t.Fatalf("a bottle short by twice the error fails the batch: %+v", b)
	}
	if _, err := label.Fills(0.7, nil); err == nil {
		t.Fatal("no bottles")
	}
	if _, err := label.Fills(0.7, []float64{-1}); err == nil {
		t.Fatal("negative fill")
	}
	if _, err := label.Fills(50, []float64{50}); err == nil {
		t.Fatal("outside the table")
	}
}

func TestTarget(t *testing.T) {
	near(t, label.Target(0.7, 0.002, 2), 0.704, 1e-12, "target")
}
