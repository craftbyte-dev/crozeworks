package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestBottle(t *testing.T) {
	r := run("bottle", "--age", "12y", "--to", "46%", "--until", "2030-12-31", "--on", "2025-03-01", kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "12 years bottled at 46.0% in 0.70 l bottles", "KB-0412", "2025-03-01", "KB-1020", "2027-03-09",
		"casks,", "bottles")
	if strings.Contains(r.out, "KB-2001") {
		t.Fatal("the 2024 octave is not of age by 2030")
	}
}

func TestBottleByYear(t *testing.T) {
	r := run("bottle", "--by-year", "--on", "2025-03-01", kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "10 years bottled at 46.0%", "year", "2025", "lpa")
}

func TestBottleNothingDue(t *testing.T) {
	r := run("bottle", "--age", "30y", "--until", "2026-01-01", "--on", "2025-03-01", hollowFork)
	code(t, r, cli.OK)
	contains(t, r, "no cask comes of age")
}

func TestBottleJSON(t *testing.T) {
	r := run("bottle", "--json", "--age", "4 years", "--to", "90 proof", "--bottle", "750 ml", "--on", "2025-03-01", hollowFork)
	code(t, r, cli.OK)
	var doc struct {
		Casks []map[string]any `json:"casks"`
	}
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Casks) != 7 || doc.Casks[0]["bottles"].(float64) < 200 {
		t.Fatalf("got %+v", doc.Casks)
	}
}

func TestBottleMistakes(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"bottle", "--age", "old", kilnbrae}, "--age"},
		{[]string{"bottle", "--to", "x", kilnbrae}, "--to"},
		{[]string{"bottle", "--bottle", "0 l", kilnbrae}, "--bottle"},
		{[]string{"bottle", "--until", "soon", kilnbrae}, "--until"},
		{[]string{"bottle", "--on", "x", kilnbrae}, "--on"},
		{[]string{"bottle"}, "one warehouse file"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != cli.Usage || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
	if r := run("bottle", "none.json"); r.code != cli.Failed {
		t.Fatal("missing file")
	}
}
