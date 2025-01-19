package strength_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/strength"
)

func TestReadingsAtTwentyNeedNoCorrection(t *testing.T) {
	for _, abv := range []float64{0.1, 0.4, 0.635, 0.9} {
		a, err := strength.Apparent(abv, 20)
		if err != nil {
			t.Fatal(err)
		}
		near(t, a, abv, 1e-6, "apparent at 20")
		tr, err := strength.True(abv, 20)
		if err != nil {
			t.Fatal(err)
		}
		near(t, tr, abv, 1e-6, "true at 20")
	}
}

func TestWarmSpiritReadsStrong(t *testing.T) {
	a, err := strength.Apparent(0.40, 30)
	if err != nil {
		t.Fatal(err)
	}
	// the tables put 40 percent at 30 C a little under four points high
	if d := a - 0.40; d < 0.025 || d > 0.045 {
		t.Fatalf("40 percent at 30 C reads %v, %v high", a, d)
	}
	c, err := strength.Apparent(0.40, 10)
	if err != nil {
		t.Fatal(err)
	}
	if c >= 0.40 {
		t.Fatalf("cold spirit should read weak, got %v", c)
	}
}

func TestTrueUndoesApparent(t *testing.T) {
	for _, temp := range []float64{-5, 8, 15, 27, 38} {
		for _, abv := range []float64{0.05, 0.42, 0.6, 0.8} {
			a, err := strength.Apparent(abv, temp)
			if err != nil {
				t.Fatal(err)
			}
			back, err := strength.True(a, temp)
			if err != nil {
				t.Fatal(err)
			}
			near(t, back, abv, 1e-6, "round trip")
		}
	}
}

func TestTrueRefusesNonsense(t *testing.T) {
	cases := []struct {
		apparent, t float64
		want        string
	}{
		{0.5, 45, "outside"},
		{1.2, 20, "not between 0 and 100"},
		{0.01, 39, "off the tables"},
		{0.995, -9, "off the tables"},
	}
	for _, c := range cases {
		_, err := strength.True(c.apparent, c.t)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%v at %v: want %q, got %v", c.apparent, c.t, c.want, err)
		}
	}
	if _, err := strength.Apparent(0.5, -20); err == nil {
		t.Fatal("cold beyond the tables accepted")
	}
}

func TestReadingCorrect(t *testing.T) {
	abv, off, err := strength.Reading{Apparent: 0.65, Temperature: 25}.Correct()
	if err != nil {
		t.Fatal(err)
	}
	if off <= 0 || abv >= 0.65 {
		t.Fatalf("a warm reading corrects down: %v %v", abv, off)
	}
	near(t, abv+off, 0.65, 1e-12, "offset")
	if _, _, err := (strength.Reading{Apparent: 0.65, Temperature: 99}).Correct(); err == nil {
		t.Fatal("hot reading accepted")
	}
}

func TestVolumeAt20(t *testing.T) {
	v, err := strength.VolumeAt20(201, 0.6, 30)
	if err != nil {
		t.Fatal(err)
	}
	if v >= 201 || v < 198 {
		t.Fatalf("warm spirit shrinks back at 20 C: %v", v)
	}
	if _, err := strength.VolumeAt20(1, 0.6, 50); err == nil {
		t.Fatal("hot volume accepted")
	}
}

func TestTable(t *testing.T) {
	rows, err := strength.Table([]float64{0.4, 0.6}, []float64{10, 20, 30})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || len(rows[0].True) != 3 {
		t.Fatalf("shape %v", rows)
	}
	for _, r := range rows {
		if !(r.True[0] > r.True[1] && r.True[1] > r.True[2]) {
			t.Fatalf("the same reading means weaker spirit when warmer: %v", r)
		}
		near(t, r.True[1], r.Apparent, 1e-6, "20 C column")
	}
	if _, err := strength.Table([]float64{0.4}, []float64{60}); err == nil {
		t.Fatal("hot column accepted")
	}
	if _, err := strength.Table([]float64{0.01}, []float64{39}); err == nil {
		t.Fatal("off-table cell accepted")
	}
}
