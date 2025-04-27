package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestSample(t *testing.T) {
	r := run("sample", "--every", "2y", "--on", "2025-03-01", kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "KB-0412  never", "12 casks due", "litres of pure alcohol")
	if strings.Contains(r.out, "KB-0688") || strings.Contains(r.out, "KB-2001") {
		t.Fatal("casks sampled or filled in the last two years are not due")
	}
	// sampled on 20 February 2023, just over two years before
	contains(t, r, "KB-1544  2023-02-20")
}

func TestSampleNoneDue(t *testing.T) {
	r := run("sample", "--every", "40 years", "--on", "2025-03-01", kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "every cask has been sampled within 40 years")
}

func TestSampleJSON(t *testing.T) {
	r := run("sample", "--json", "--every", "1y", "--draw", "0.1 l", "--on", "2025-03-01", kilnbrae)
	code(t, r, cli.OK)
	var doc struct {
		Due  []map[string]any `json:"due"`
		Draw float64          `json:"draw_l"`
	}
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Due) != 13 || doc.Draw != 1.3 {
		t.Fatalf("got %+v", doc)
	}
}

func TestSampleMistakes(t *testing.T) {
	for _, args := range [][]string{{"sample"}, {"sample", "--every", "0 days", kilnbrae},
		{"sample", "--draw", "x", kilnbrae}, {"sample", "--on", "x", kilnbrae}} {
		if r := run(args...); r.code != cli.Usage {
			t.Fatalf("%v: got %d %q", args, r.code, r.err)
		}
	}
	if r := run("sample", "none.json"); r.code != cli.Failed {
		t.Fatal("missing file")
	}
}
