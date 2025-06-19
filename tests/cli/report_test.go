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

func TestReportComingOfAgeAndSamples(t *testing.T) {
	r := run("report", "--on", "2025-03-01", "--age", "10y", "--sample-every", "2y", kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "## Coming of age", "Casks reaching 10 years in the year from 1 March 2025",
		"- KB-1020 on 9 March 2025:", "bottles", "## Samples due", "12 casks unsampled for 2 years or more: KB-")
	r = run("report", "--on", "2025-03-01", "--age", "40y", "--sample-every", "40y", kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "None.", "Every cask has been sampled within 40 years.")
	r = run("report", "--on", "2025-03-01", "--to", "40%", "--bottle", "1 l", "--years", "3", kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "at 40.0% in 1.00 l bottles", "## Forecast", "by 1 March 2028 the stock would be", "in 3 years")
	for _, args := range [][]string{{"report", "--age", "old", kilnbrae}, {"report", "--sample-every", "0 days", kilnbrae},
		{"report", "--to", "x", kilnbrae}, {"report", "--bottle", "0 l", kilnbrae}, {"report", "--years", "0", kilnbrae}} {
		if r := run(args...); r.code != cli.Usage {
			t.Fatalf("%v: got %d", args, r.code)
		}
	}
}
