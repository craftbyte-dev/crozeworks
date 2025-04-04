package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestReport(t *testing.T) {
	r := run("report", "--on", "2025-03-01", kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "# Kilnbrae warehouse 3", "reported on 1 March 2025", "## Stock", "14 casks hold an estimated",
		"| KB-0412 | butt |", "| 2019-11-21 |", "## Casks to look at", "KB-0413 is leaking", "## Lint",
		"note, the warehouse: 1 casks have no place")
}

func TestReportQuietWarehouse(t *testing.T) {
	path := writeFile(t, "w.json", `{"name": "Quiet", "casks": [{"id": "a", "type": "barrel", "filled": "2024-01-10",
	  "strength": "63.5%", "at": {"floor": 0, "rick": "A", "tier": 1, "position": 1}}]}`)
	r := run("report", "--on", "2025-03-01", path)
	code(t, r, cli.OK)
	contains(t, r, "Every gauged cask has lost about the angels' share.", "Nothing to look at.")
}

func TestReportToAFile(t *testing.T) {
	out := filepath.Join(t.TempDir(), "report.md")
	r := run("report", "--on", "2025-03-01", "--out", out, "--units", "us", hollowFork)
	code(t, r, cli.OK)
	if r.out != "" {
		t.Fatal("the report went to the file")
	}
	raw, err := os.ReadFile(out)
	if err != nil || !strings.Contains(string(raw), "us gal") || !strings.Contains(string(raw), "C-21-0046") {
		t.Fatalf("got %v %s", err, raw)
	}
}

func TestReportMistakes(t *testing.T) {
	for _, args := range [][]string{{"report"}, {"report", "--on", "x", kilnbrae}, {"report", "--units", "x", kilnbrae}} {
		if r := run(args...); r.code != cli.Usage {
			t.Fatalf("%v: got %d %q", args, r.code, r.err)
		}
	}
	if r := run("report", "none.json"); r.code != cli.Failed {
		t.Fatal("missing file")
	}
	if r := run("report", "--out", filepath.Join(t.TempDir(), "no", "r.md"), kilnbrae); r.code != cli.Failed {
		t.Fatal("unwritable file")
	}
}
