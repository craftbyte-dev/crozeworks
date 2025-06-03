package mature_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/mature"
)

func TestGrid(t *testing.T) {
	temps := []float64{10, 20, 30}
	hums := []float64{0.5, 0.7, 0.9}
	g, err := mature.Grid(barrel, 0.635, temps, hums)
	if err != nil {
		t.Fatal(err)
	}
	if len(g) != 3 || len(g[0]) != 3 {
		t.Fatalf("shape %d by %d", len(g), len(g[0]))
	}
	for i := range temps {
		for j := range hums {
			c := g[i][j]
			if c.Temp != temps[i] || c.Humidity != hums[j] || c.Loss <= 0 {
				t.Fatalf("cell %+v", c)
			}
			if i > 0 && c.Loss <= g[i-1][j].Loss {
				t.Fatal("warmer air takes more")
			}
			if j > 0 && c.Change >= g[i][j-1].Change {
				t.Fatal("damper air lowers the strength more")
			}
		}
	}
	if g[0][2].Change >= 0 || g[2][0].Change <= 0 {
		t.Fatalf("cool and damp lowers the strength, hot and dry raises it: %+v %+v", g[0][2], g[2][0])
	}
}

func TestBalance(t *testing.T) {
	h, err := mature.Balance(barrel, 0.635, 15)
	if err != nil {
		t.Fatal(err)
	}
	if h < 0.5 || h > 0.85 {
		t.Fatalf("the strength holds at %v humidity at 15 C", h)
	}
	g, _ := mature.Grid(barrel, 0.635, []float64{15}, []float64{h})
	if c := g[0][0].Change; c > 1e-4 || c < -1e-4 {
		t.Fatalf("change at the balance %v", c)
	}
	warm, _ := mature.Balance(barrel, 0.635, 25)
	if warm >= h+0.05 || warm <= h-0.2 {
		t.Logf("balance moves little with warmth: %v at 25 C against %v at 15 C", warm, h)
	}
}

func TestGridMistakes(t *testing.T) {
	if _, err := mature.Grid(barrel, 0.6, nil, []float64{0.5}); err == nil {
		t.Fatal("no temperatures")
	}
	if _, err := mature.Grid(barrel, 0.6, []float64{10}, []float64{1.2}); err == nil || !strings.Contains(err.Error(), "not air") {
		t.Fatalf("got %v", err)
	}
	if _, err := mature.Grid(mature.Cask{}, 0.6, []float64{10}, []float64{0.5}); err == nil {
		t.Fatal("no cask")
	}
	if _, err := mature.Balance(mature.Cask{}, 0.6, 10); err == nil {
		t.Fatal("no cask")
	}
}
