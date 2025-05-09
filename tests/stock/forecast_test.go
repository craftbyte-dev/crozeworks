package stock_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/stock"
)

func TestForecast(t *testing.T) {
	f := load(t)
	points, err := stock.Forecast(f, on, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(points) != 6 || !points[0].Date.Equal(on) || points[5].Date.Year() != 2030 {
		t.Fatalf("got %d points", len(points))
	}
	if points[0].Lost != 0 || points[0].Casks != 14 {
		t.Fatalf("first point %+v", points[0])
	}
	for i := 1; i < len(points); i++ {
		p := points[i]
		if p.Volume >= points[i-1].Volume || p.Lost <= 0 || p.LostAlcohol <= 0 {
			t.Fatalf("year %d: %+v", i, p)
		}
		// a damp Scottish dunnage store loses about two percent a year
		if share := p.Lost / points[i-1].Volume; share < 0.012 || share > 0.03 {
			t.Fatalf("year %d lost %v", i, share)
		}
	}
	s := stock.Share(points)
	if s < 0.08 || s > 0.16 {
		t.Fatalf("five years took %v of the alcohol", s)
	}
}

func TestForecastPicksUpLaterFills(t *testing.T) {
	f := load(t)
	points, err := stock.Forecast(f, on.AddDate(-2, 0, 0), 2)
	if err != nil {
		t.Fatal(err)
	}
	if points[0].Casks != 13 || points[2].Casks != 14 {
		t.Fatalf("casks %d then %d", points[0].Casks, points[2].Casks)
	}
}

func TestForecastMistakes(t *testing.T) {
	f := load(t)
	if _, err := stock.Forecast(f, on, 0); err == nil || !strings.Contains(err.Error(), "1 to 50") {
		t.Fatalf("got %v", err)
	}
	if stock.Share(nil) != 0 {
		t.Fatal("no points")
	}
}
