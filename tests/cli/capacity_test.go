package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestCapacity(t *testing.T) {
	r := run("capacity", "--ricks", "3", "--tiers", "3", "--places", "4", "--on", "2025-03-01", kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "Kilnbrae warehouse 3 holds 13 casks in 108 places: 95 free, 12% full",
		"floor  casks  free", "0      5      31", "put KB-1904 at floor 0 rick A tier 1 place 3")
}

func TestCapacityOutsideTheRacking(t *testing.T) {
	r := run("capacity", "--ricks", "2", "--places", "4", "--on", "2025-03-01", kilnbrae)
	code(t, r, cli.Findings)
	contains(t, r, "placed outside the racking: KB-1544, KB-1545, KB-1702, KB-1903")
	r = run("capacity", "--ricks", "9", "--places", "3", "--numbered", "--on", "2025-03-01", hollowFork)
	code(t, r, cli.Findings)
	contains(t, r, "placed outside the racking")
}

func TestCapacityJSON(t *testing.T) {
	r := run("capacity", "--json", "--ricks", "3", "--places", "4", "--on", "2025-03-01", kilnbrae)
	code(t, r, cli.OK)
	var doc map[string]any
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["capacity"].(float64) != 108 || len(doc["suggest"].(map[string]any)) != 1 {
		t.Fatalf("got %v", doc)
	}
}

func TestCapacityMistakes(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"capacity", kilnbrae}, "give the --ricks"},
		{[]string{"capacity", "--ricks", "3", "--places", "4", "--tiers", "9", kilnbrae}, "stacks 3 high"},
		{[]string{"capacity", "--ricks", "3", "--places", "4", "--on", "x", kilnbrae}, "--on"},
		{[]string{"capacity", "--ricks", "3", "--places", "4"}, "one warehouse file"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != cli.Usage || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
	if r := run("capacity", "--ricks", "3", "--places", "4", "none.json"); r.code != cli.Failed {
		t.Fatal("missing file")
	}
}
