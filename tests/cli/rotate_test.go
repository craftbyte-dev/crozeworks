package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestRotate(t *testing.T) {
	r := run("rotate", "--gap", "0.5", "--on", "2025-03-01", hollowFork)
	code(t, r, cli.OK)
	contains(t, r, "2019 fill: swap C-19-010", "with C-19-0611 (floor 0 rick 9 tier 1 place 3")
}

func TestRotateNothingToDo(t *testing.T) {
	r := run("rotate", "--gap", "5", "--on", "2025-03-01", kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "has matured within 5.0 years at 15 C of itself")
}

func TestRotateDoses(t *testing.T) {
	r := run("rotate", "--doses", "--on", "2025-03-01", hollowFork)
	code(t, r, cli.OK)
	contains(t, r, "matured as if at 15 C", "C-19-0101")
	lines := strings.Split(strings.TrimSpace(r.out), "\n")
	if !strings.Contains(lines[1], "floor 6") {
		t.Fatalf("the top floor matures furthest:\n%s", r.out)
	}
}

func TestRotateJSON(t *testing.T) {
	r := run("rotate", "--json", "--gap", "0.5", "--on", "2025-03-01", hollowFork)
	code(t, r, cli.OK)
	var doc struct {
		Swaps []map[string]any `json:"swaps"`
	}
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Swaps) == 0 || doc.Swaps[0]["batch"].(float64) != 2019 {
		t.Fatalf("got %+v", doc)
	}
}

func TestRotateMistakes(t *testing.T) {
	for _, args := range [][]string{{"rotate"}, {"rotate", "--gap", "-1", kilnbrae}, {"rotate", "--on", "x", kilnbrae}} {
		if r := run(args...); r.code != cli.Usage {
			t.Fatalf("%v: got %d %q", args, r.code, r.err)
		}
	}
	if r := run("rotate", "none.json"); r.code != cli.Failed {
		t.Fatal("missing file")
	}
}
