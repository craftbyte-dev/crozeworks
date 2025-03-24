package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestLeaksFindsTheLeaker(t *testing.T) {
	r := run("leaks", "--on", "2025-03-01", kilnbrae)
	code(t, r, cli.Findings)
	contains(t, r, "KB-0413", "leaking", "2014-11-20", "2019-11-21", "371.0 l", "10 casks have no gauge")
	if strings.Contains(r.out, "KB-0412") {
		t.Fatal("sound casks are left out unless asked")
	}
}

func TestLeaksAll(t *testing.T) {
	r := run("leaks", "--all", "--on", "2025-03-01", kilnbrae)
	code(t, r, cli.Findings)
	contains(t, r, "KB-0412", "sound", "KB-1020")
}

func TestLeaksBeforeTheLeak(t *testing.T) {
	r := run("leaks", "--on", "2016-01-01", kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "every gauged cask has lost about the angels' share")
}

func TestLeaksLooserLimits(t *testing.T) {
	r := run("leaks", "--litres", "20", "--on", "2025-03-01", kilnbrae)
	code(t, r, cli.OK)
}

func TestLeaksJSON(t *testing.T) {
	r := run("leaks", "--json", "--on", "2025-03-01", kilnbrae)
	code(t, r, cli.Findings)
	var doc struct {
		Leaking int              `json:"leaking"`
		Casks   []map[string]any `json:"casks"`
	}
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Leaking != 1 || doc.Casks[0]["id"] != "KB-0413" || doc.Casks[0]["excess_l_a_year"].(float64) < 5 {
		t.Fatalf("got %+v", doc)
	}
}

func TestLeaksMistakes(t *testing.T) {
	for _, args := range [][]string{
		{"leaks", "--litres", "0", kilnbrae},
		{"leaks", "--ratio", "1", kilnbrae},
		{"leaks", "--on", "x", kilnbrae},
		{"leaks"},
	} {
		if r := run(args...); r.code != cli.Usage {
			t.Fatalf("%v: got %d %q", args, r.code, r.err)
		}
	}
	if r := run("leaks", "none.json"); r.code != cli.Failed {
		t.Fatal("missing file")
	}
}
