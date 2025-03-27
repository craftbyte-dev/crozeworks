package solera_test

import (
	"testing"

	"github.com/craftbyte-dev/crozeworks/solera"
)

func TestSteady(t *testing.T) {
	near(t, solera.Steady(bodega), 9, 1e-12, "three scales drawn a third a year")
	s := bodega
	s.NewAge, s.PerYear, s.Share = 1, 3, 0.1
	near(t, solera.Steady(s), 1+3*(1.0/3)/0.1, 1e-12, "three sacas of a tenth")
}

func TestQuantilesAndShares(t *testing.T) {
	sacas, err := solera.Run(bodega, 200)
	if err != nil {
		t.Fatal(err)
	}
	r := sacas[199].Rows[0]
	med := r.Quantile(bodega, 0.5)
	if med <= 1 || med >= r.MeanAge(bodega) {
		// the ages trail off a long way to the old side, so the median is under the mean
		t.Fatalf("median %v mean %v", med, r.MeanAge(bodega))
	}
	if r.Quantile(bodega, 0) > r.Quantile(bodega, 0.1) || r.Quantile(bodega, 1) < r.Quantile(bodega, 0.9) {
		t.Fatal("quantiles rise")
	}
	if r.Quantile(bodega, 2) != r.Quantile(bodega, 1) {
		t.Fatal("quantiles clip to one")
	}
	near(t, r.Older(bodega, 0), 1, 1e-9, "all wine is at least new")
	if o := r.Older(bodega, 20); o <= 0 || o >= 0.2 {
		t.Fatalf("some but little of the solera is over twenty: %v", o)
	}
	if old := r.Oldest(bodega, 0.01); old < 18 || old > 40 {
		t.Fatalf("a hundredth of the solera is older than %v", old)
	}
	empty := solera.Row{}
	if empty.Quantile(bodega, 0.5) != 0 || empty.Older(bodega, 1) != 0 || empty.Oldest(bodega, 0.1) != 0 {
		t.Fatal("empty row")
	}
}

func TestSettled(t *testing.T) {
	sacas, _ := solera.Run(bodega, 120)
	n, ok := solera.Settled(sacas, bodega, 0.02)
	if !ok || n < 10 || n > 60 {
		t.Fatalf("settles within two percent at saca %d (%v)", n, ok)
	}
	short, _ := solera.Run(bodega, 5)
	if _, ok := solera.Settled(short, bodega, 0.02); ok {
		t.Fatal("five sacas is not settled")
	}
}

func TestFounding(t *testing.T) {
	f10 := solera.Founding(bodega, 10)
	f30 := solera.Founding(bodega, 30)
	if f10 <= f30 || f10 <= 0 || f10 >= 1 {
		t.Fatalf("founding wine thins out: %v then %v", f10, f30)
	}
	bad := bodega
	bad.Scales = 0
	if solera.Founding(bad, 10) != 0 {
		t.Fatal("bad system")
	}
}
