package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestCask(t *testing.T) {
	r := run("cask", "KB-0688", "--on", "2025-03-01", kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "KB-0688: a hogshead of american white oak, char 3, fill 2, held bourbon before",
		"holds malt, filled 2 May 2012 with 246.0 l at 63.5%", "lies at floor 0 rick A tier 2 place 1",
		"gauged 4 May 2017:", "at 61.6%", "12 years 9 months old", "from its gauge of 2017-05-04",
		"its gauges say it is sound", "the oak has given colour")
}

func TestCaskNeverGauged(t *testing.T) {
	r := run("cask", "--on", "2025-03-01", hollowFork, "c-21-0045")
	code(t, r, cli.OK)
	contains(t, r, "C-21-0045: a barrel", "holds rye", "it has never been gauged", "from its fill", "us gal")
}

func TestCaskLeaking(t *testing.T) {
	r := run("cask", "KB-0413", "--on", "2025-03-01", kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "its gauges say it is leaking")
	r = run("cask", "KB-1904", "--on", "2025-03-01", kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "lies at no place", "holds grain")
}

func TestCaskJSON(t *testing.T) {
	r := run("cask", "KB-0412", "--json", "--on", "2025-03-01", kilnbrae)
	code(t, r, cli.OK)
	var doc map[string]any
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["verdict"] != "sound" || len(doc["gauges"].([]any)) != 2 || doc["estimate_from"] != "2019-11-21" {
		t.Fatalf("got %v", doc)
	}
}

func TestCaskMistakes(t *testing.T) {
	for _, args := range [][]string{{"cask", kilnbrae}, {"cask", "KB-0412", "--on", "x", kilnbrae}} {
		if r := run(args...); r.code != cli.Usage {
			t.Fatalf("%v: got %d %q", args, r.code, r.err)
		}
	}
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"cask", "KB-9", kilnbrae}, `no cask "KB-9"`},
		{[]string{"cask", "KB-2001", "--on", "2020-01-01", kilnbrae}, "not filled until"},
		{[]string{"cask", "KB-2001", "none.json"}, "could not read"},
	} {
		r := run(c.args...)
		if r.code != cli.Failed || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
