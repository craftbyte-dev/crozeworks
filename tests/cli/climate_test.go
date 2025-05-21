package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

const logger = "../../examples/kilnbrae-logger.csv"

func TestClimatePreset(t *testing.T) {
	r := run("climate", "--climate", "kentucky", "--store", "rickhouse")
	code(t, r, cli.OK)
	contains(t, r, "kentucky air around a rickhouse store", "Jan", "Dec", "after a year:", "floor", "points")
	lines := strings.Split(strings.TrimSpace(r.out), "\n")
	top := lines[len(lines)-1]
	if !strings.HasPrefix(strings.TrimSpace(top), "6 ") || !strings.Contains(top, "+") {
		t.Fatalf("the top floor of a rickhouse gains strength: %q", top)
	}
}

func TestClimateFromALog(t *testing.T) {
	r := run("climate", "--log", logger)
	code(t, r, cli.OK)
	contains(t, r, "logged air around a dunnage store", "Jul", "-0.")
	r = run("climate", "--log", logger, "--units", "us", "--floors", "1")
	code(t, r, cli.OK)
	contains(t, r, " F")
}

func TestClimateJSON(t *testing.T) {
	r := run("climate", "--json", "--climate", "barbados", "--store", "racked", "--floors", "2")
	code(t, r, cli.OK)
	var doc struct {
		Months []map[string]float64 `json:"months"`
		Floors []map[string]any     `json:"floors"`
	}
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Months) != 12 || len(doc.Floors) != 2 || doc.Floors[0]["loss"].(float64) < 0.04 {
		t.Fatalf("got %+v", doc)
	}
}

func TestClimateMistakes(t *testing.T) {
	for _, args := range [][]string{{"climate", "--climate", "mars"}, {"climate", "--store", "cave"},
		{"climate", "--floors", "20"}, {"climate", "--units", "x"}, {"climate", "f"}} {
		if r := run(args...); r.code != cli.Usage {
			t.Fatalf("%v: got %d %q", args, r.code, r.err)
		}
	}
	bad := writeFile(t, "log.csv", "time,temp,rh\n2024-01-01,9,80\n")
	for _, args := range [][]string{{"climate", "--log", "none.csv"}, {"climate", "--log", bad},
		{"climate", "--log", writeFile(t, "x.csv", "")}} {
		if r := run(args...); r.code != cli.Failed {
			t.Fatalf("%v: got %d %q", args, r.code, r.err)
		}
	}
}
