package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
	"github.com/craftbyte-dev/crozeworks/version"
)

func TestNoArgumentsShowsTheCommands(t *testing.T) {
	r := run()
	if r.code != cli.Usage || !strings.Contains(r.err, "catalogue") {
		t.Fatalf("got %d %q", r.code, r.err)
	}
}

func TestVersion(t *testing.T) {
	for _, a := range []string{"version", "--version"} {
		r := run(a)
		code(t, r, cli.OK)
		if r.out != "crozeworks "+version.Number+"\n" {
			t.Fatalf("got %q", r.out)
		}
	}
}

func TestUnknownCommand(t *testing.T) {
	r := run("taste")
	if r.code != cli.Usage || !strings.Contains(r.err, `no command "taste"`) {
		t.Fatalf("got %d %q", r.code, r.err)
	}
}

func TestHelp(t *testing.T) {
	r := run("help")
	code(t, r, cli.OK)
	contains(t, r, "commands:", "catalogue")
	r = run("help", "catalogue")
	code(t, r, cli.OK)
	contains(t, r, "usage: crozeworks catalogue", "example: crozeworks catalogue", "--units", "--json")
	r = run("help", "nothing")
	if r.code != cli.Usage {
		t.Fatalf("got %d", r.code)
	}
	r = run("catalogue", "-h")
	code(t, r, cli.OK)
	contains(t, r, "usage: crozeworks catalogue")
}

func TestCatalogue(t *testing.T) {
	r := run("catalogue")
	code(t, r, cli.OK)
	contains(t, r, "barrel", "199.6 l", "829 mm", "hogshead", "drum", "american white")
	lines := strings.Split(strings.TrimSpace(r.out), "\n")
	if !strings.Contains(lines[1], "firkin") {
		t.Fatalf("smallest first: %q", lines[1])
	}
}

func TestCatalogueInUSUnits(t *testing.T) {
	r := run("catalogue", "--units", "us")
	code(t, r, cli.OK)
	contains(t, r, "52.72 us gal", "32.64 in", "lb")
}

func TestCatalogueJSON(t *testing.T) {
	r := run("catalogue", "--json")
	code(t, r, cli.OK)
	var rows []map[string]any
	if err := json.Unmarshal([]byte(r.out), &rows); err != nil {
		t.Fatal(err)
	}
	if rows[0]["name"] != "firkin" || rows[0]["nominal_l"].(float64) != 40.9 {
		t.Fatalf("first row %v", rows[0])
	}
}

func TestCatalogueRefusesFilesAndBadUnits(t *testing.T) {
	r := run("catalogue", "casks.json")
	if r.code != cli.Usage || !strings.Contains(r.err, "takes no file") {
		t.Fatalf("got %d %q", r.code, r.err)
	}
	r = run("catalogue", "--units", "cubits")
	if r.code != cli.Usage || !strings.Contains(r.err, "--units") {
		t.Fatalf("got %d %q", r.code, r.err)
	}
	r = run("catalogue", "--colour")
	if r.code != cli.Usage {
		t.Fatalf("got %d", r.code)
	}
}
