package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestForecast(t *testing.T) {
	r := run("forecast", "--years", "8", "--on", "2025-03-01", kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "Kilnbrae warehouse 3 from 1 March 2025, with nothing bottled or added", "2025-03-01  14",
		"2033-03-01", "the angels take", "over 8 years")
	if strings.Count(r.out, "lpa") != 18 {
		t.Fatalf("nine lines of two figures:\n%s", r.out)
	}
}

func TestForecastDraws(t *testing.T) {
	out := filepath.Join(t.TempDir(), "f.svg")
	r := run("forecast", "--years", "4", "--svg", out, "--units", "us", "--on", "2025-03-01", hollowFork)
	code(t, r, cli.OK)
	raw, err := os.ReadFile(out)
	if err != nil || !strings.Contains(string(raw), "stock in bond") || !strings.Contains(string(raw), "volume, us gal") {
		t.Fatalf("got %v", err)
	}
}

func TestForecastJSON(t *testing.T) {
	r := run("forecast", "--json", "--years", "3", "--on", "2025-03-01", kilnbrae)
	code(t, r, cli.OK)
	var doc struct {
		Share float64          `json:"share_lost"`
		Years []map[string]any `json:"years"`
	}
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Years) != 4 || doc.Share <= 0 || doc.Share > 0.1 {
		t.Fatalf("got %+v", doc)
	}
}

func TestForecastMistakes(t *testing.T) {
	for _, args := range [][]string{{"forecast"}, {"forecast", "--years", "0", kilnbrae}, {"forecast", "--on", "x", kilnbrae},
		{"forecast", "--units", "x", kilnbrae}} {
		if r := run(args...); r.code != cli.Usage {
			t.Fatalf("%v: got %d %q", args, r.code, r.err)
		}
	}
	if r := run("forecast", "none.json"); r.code != cli.Failed {
		t.Fatal("missing file")
	}
	if r := run("forecast", "--svg", filepath.Join(t.TempDir(), "no", "f.svg"), "--years", "1", kilnbrae); r.code != cli.Failed {
		t.Fatal("unwritable")
	}
}
