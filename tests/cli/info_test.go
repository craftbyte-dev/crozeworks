package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

// kilnbrae is the example Speyside warehouse.
const kilnbrae = "../../examples/kilnbrae.json"

func TestInfo(t *testing.T) {
	r := run("info", "--on", "2025-03-01", kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "Kilnbrae warehouse 3: a dunnage store of 3 floors in north east Scotland",
		"14 casks", "on 1 March 2025 the youngest is 1 year 1 month old and the oldest 15 years 3 months",
		"butt", "hogshead  4", "no place  1")
}

func TestInfoBeforeSomeFills(t *testing.T) {
	r := run("info", "--on", "2020-01-01", kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "some casks are filled after that date")
}

func TestInfoJSON(t *testing.T) {
	r := run("info", "--on", "2025-03-01", "--json", kilnbrae)
	code(t, r, cli.OK)
	var doc map[string]any
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["casks"].(float64) != 14 || doc["unplaced"].(float64) != 1 || doc["by_size"].(map[string]any)["butt"].(float64) != 2 {
		t.Fatalf("got %v", doc)
	}
}

func TestInfoEmptyWarehouse(t *testing.T) {
	path := writeFile(t, "w.json", `{"name": "Empty"}`)
	r := run("info", path)
	code(t, r, cli.OK)
	contains(t, r, "no casks")
	r = run("info", "--json", path)
	code(t, r, cli.OK)
	if strings.Contains(r.out, "oldest") {
		t.Fatal("no ages for no casks")
	}
}

func TestInfoMistakes(t *testing.T) {
	r := run("info")
	if r.code != cli.Usage || !strings.Contains(r.err, "give one warehouse file, not 0") {
		t.Fatalf("got %d %q", r.code, r.err)
	}
	r = run("info", "--on", "1/3/2025", kilnbrae)
	if r.code != cli.Usage || !strings.Contains(r.err, "--on") {
		t.Fatalf("got %d %q", r.code, r.err)
	}
	r = run("info", "--units", "x", kilnbrae)
	if r.code != cli.Usage {
		t.Fatalf("got %d %q", r.code, r.err)
	}
	r = run("info", "no-such.json")
	if r.code != cli.Failed || !strings.Contains(r.err, "could not read") {
		t.Fatalf("got %d %q", r.code, r.err)
	}
}
