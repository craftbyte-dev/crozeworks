package solera_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/solera"
)

func near(t *testing.T, got, want, tol float64, what string) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("%s: got %v, want %v (within %v)", what, got, want, tol)
	}
}

var bodega = solera.System{Scales: 3, Volume: 5000, Share: 1.0 / 3, PerYear: 1}

func TestRowsStayFull(t *testing.T) {
	s := bodega
	s.Loss = 0.04
	sacas, err := solera.Run(s, 20)
	if err != nil {
		t.Fatal(err)
	}
	for _, saca := range sacas {
		for i, r := range saca.Rows {
			near(t, r.Volume(), 5000, 1e-6, "row topped up")
			if i > 0 && r.MeanAge(s) > saca.Rows[i-1].MeanAge(s)+1e-9 {
				t.Fatalf("saca %d: row %d is older than the row below it", saca.Number, i)
			}
		}
	}
	// a third of the solera after a year's four percent loss
	near(t, sacas[0].Drawn, 5000*0.96/3, 1e-6, "drawn")
}

func TestSteadyAgeWithoutLoss(t *testing.T) {
	sacas, err := solera.Run(bodega, 300)
	if err != nil {
		t.Fatal(err)
	}
	last := sacas[len(sacas)-1]
	// each scale adds the interval over the share to what it passes down
	near(t, last.DrawAge, 3*1/(1.0/3), 0.01, "drawn wine settles at nine years")
	near(t, last.Rows[2].MeanAge(bodega), 1*(1-1.0/3)/(1.0/3), 0.01, "the top criadera")
	if sacas[0].DrawAge != 1 {
		t.Fatalf("the first saca draws year old wine: %v", sacas[0].DrawAge)
	}
}

func TestOlderStartAndNewWine(t *testing.T) {
	s := bodega
	s.StartAge, s.NewAge = 4, 1
	sacas, err := solera.Run(s, 400)
	if err != nil {
		t.Fatal(err)
	}
	near(t, sacas[399].DrawAge, 1+9, 0.01, "new wine's own age carries through")
	near(t, sacas[0].DrawAge, 5, 1e-9, "the founding wine at first")
}

func TestMoreSacasAYear(t *testing.T) {
	s := bodega
	s.PerYear, s.Share = 4, 0.25
	sacas, err := solera.Run(s, 400)
	if err != nil {
		t.Fatal(err)
	}
	near(t, sacas[399].DrawAge, 3*0.25/0.25, 0.01, "four sacas of a quarter each give three years")
	near(t, sacas[399].Year, 100, 1e-9, "a hundred years")
}

func TestValidate(t *testing.T) {
	cases := []struct {
		mod  func(*solera.System)
		want string
	}{
		{func(s *solera.System) { s.Scales = 0 }, "scales"},
		{func(s *solera.System) { s.Volume = 0 }, "volume"},
		{func(s *solera.System) { s.Share = 0.8 }, "at most half"},
		{func(s *solera.System) { s.PerYear = 0 }, "sacas a year"},
		{func(s *solera.System) { s.Loss = 0.5 }, "bodega"},
		{func(s *solera.System) { s.NewAge = -1 }, "negative"},
	}
	for _, c := range cases {
		s := bodega
		c.mod(&s)
		if _, err := solera.Run(s, 10); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("want %q, got %v", c.want, err)
		}
	}
	if _, err := solera.Run(bodega, 0); err == nil {
		t.Fatal("no sacas accepted")
	}
	if (solera.Row{}).MeanAge(bodega) != 0 {
		t.Fatal("empty row")
	}
}
