package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

// hollowFork is the example Kentucky rickhouse. It keeps one slip on purpose: a barrel on
// the fourth tier of a rick that stacks three high.
const hollowFork = "../../examples/hollow-fork.json"

func TestLintCleanExample(t *testing.T) {
	r := run("lint", "--on", "2025-03-01", kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "1 casks have no place")
}

func TestLintFindsTheSlip(t *testing.T) {
	r := run("lint", "--on", "2025-03-01", kilnbrae, hollowFork)
	code(t, r, cli.Findings)
	contains(t, r, "hollow-fork.json: C-21-0046: warning: on tier 4 of a rickhouse store, which stacks 3 high")
}

func TestLintNothingToSee(t *testing.T) {
	path := writeFile(t, "w.json", `{"name": "Empty"}`)
	r := run("lint", path)
	code(t, r, cli.OK)
	contains(t, r, "nothing to look at")
}

func TestLintOverdue(t *testing.T) {
	r := run("lint", "--on", "2025-03-01", "--overdue", "1 year", hollowFork)
	code(t, r, cli.Findings)
	contains(t, r, "C-19-0102: note: not gauged for 6 years")
}

func TestLintJSON(t *testing.T) {
	r := run("lint", "--json", "--on", "2025-03-01", hollowFork)
	code(t, r, cli.Findings)
	var doc struct {
		Warnings int              `json:"warnings"`
		Findings []map[string]any `json:"findings"`
	}
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Warnings != 1 || doc.Findings[0]["cask"] != "C-21-0046" {
		t.Fatalf("got %+v", doc)
	}
	path := writeFile(t, "w.json", `{"name": "Empty"}`)
	r = run("lint", "--json", path)
	code(t, r, cli.OK)
	if !strings.Contains(r.out, `"findings": []`) {
		t.Fatalf("got %s", r.out)
	}
}

func TestLintMistakes(t *testing.T) {
	for _, args := range [][]string{{"lint"}, {"lint", "--on", "x", kilnbrae}, {"lint", "--overdue", "soon", kilnbrae}} {
		if r := run(args...); r.code != cli.Usage {
			t.Fatalf("%v: got %d %q", args, r.code, r.err)
		}
	}
	if r := run("lint", kilnbrae, "none.json"); r.code != cli.Failed {
		t.Fatal("missing file")
	}
}
