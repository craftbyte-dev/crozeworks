package cli_test

import (
	"encoding/json"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

const kilnbrae2023 = "../../examples/kilnbrae-2023.json"

func TestCompare(t *testing.T) {
	r := run("compare", kilnbrae2023, kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "KB-2001  added", "KB-0177  removed", "KB-1702  moved", "KB-0688  sampled",
		"1 casks in, 1 out, 1 moved, 0 gauged, 1 sampled, 0 corrected")
}

func TestCompareCheck(t *testing.T) {
	r := run("compare", "--check", kilnbrae2023, kilnbrae)
	code(t, r, cli.Findings)
	r = run("compare", "--check", kilnbrae, kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "no changes")
}

func TestCompareJSON(t *testing.T) {
	r := run("compare", "--json", kilnbrae2023, kilnbrae)
	code(t, r, cli.OK)
	var rows []map[string]string
	if err := json.Unmarshal([]byte(r.out), &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 4 || rows[0]["kind"] != "added" {
		t.Fatalf("got %v", rows)
	}
}

func TestCompareMistakes(t *testing.T) {
	if r := run("compare", kilnbrae); r.code != cli.Usage {
		t.Fatalf("one file: %d", r.code)
	}
	if r := run("compare", "none.json", kilnbrae); r.code != cli.Failed {
		t.Fatalf("missing before: %d", r.code)
	}
	if r := run("compare", kilnbrae, "none.json"); r.code != cli.Failed {
		t.Fatalf("missing after: %d", r.code)
	}
}
