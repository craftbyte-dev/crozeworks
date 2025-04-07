package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestMapByAge(t *testing.T) {
	r := run("map", "--on", "2025-03-01", kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "floor 2\n  rick C\n    tier 2: 1 KB-1702 (3 to 8 years), 2 KB-1903 (under 3 years)",
		"floor 0\n  rick A\n    tier 3: 1 KB-2001 (under 3 years)", "1 KB-0412 (12 to 18 years)", "1 casks have no place")
	if strings.Index(r.out, "floor 2") > strings.Index(r.out, "floor 0") {
		t.Fatal("the top floor first")
	}
}

func TestMapByFillAndLeak(t *testing.T) {
	r := run("map", "--colour", "fill", "--on", "2025-03-01", kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "KB-1544 (first fill)", "KB-0689 (third fill or later)", "KB-0412 (second fill)")
	r = run("map", "--colour", "leak", "--on", "2025-03-01", kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "KB-0413 (leaking)", "KB-0412 (sound)", "KB-1021 (never gauged)")
}

func TestMapDraws(t *testing.T) {
	out := filepath.Join(t.TempDir(), "map.svg")
	r := run("map", "--colour", "leak", "--svg", out, "--on", "2025-03-01", hollowFork)
	code(t, r, cli.OK)
	raw, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Hollow Fork rickhouse C by leak, 1 March 2025", "floor 6", "rick 2", "never gauged"} {
		if !strings.Contains(string(raw), want) {
			t.Fatalf("lacks %q", want)
		}
	}
}

func TestMapBeforeFills(t *testing.T) {
	r := run("map", "--on", "2016-01-01", kilnbrae)
	code(t, r, cli.OK)
	if strings.Contains(r.out, "KB-2001") {
		t.Fatal("an unfilled cask is not on the map")
	}
}

func TestMapMistakes(t *testing.T) {
	for _, args := range [][]string{{"map"}, {"map", "--colour", "rainbow", kilnbrae}, {"map", "--on", "x", kilnbrae}} {
		if r := run(args...); r.code != cli.Usage {
			t.Fatalf("%v: got %d %q", args, r.code, r.err)
		}
	}
	if r := run("map", "none.json"); r.code != cli.Failed {
		t.Fatal("missing file")
	}
	if r := run("map", "--svg", filepath.Join(t.TempDir(), "no", "m.svg"), kilnbrae); r.code != cli.Failed {
		t.Fatal("unwritable file")
	}
}
