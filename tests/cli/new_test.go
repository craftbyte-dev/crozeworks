package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
	"github.com/craftbyte-dev/crozeworks/warehouse"
)

func TestNewWritesAFileThatReads(t *testing.T) {
	r := run("new", "--name", "Warehouse 9", "--casks", "40", "--type", "hogshead", "--filled", "2024-05-01")
	code(t, r, cli.OK)
	f, err := warehouse.Parse(strings.NewReader(r.out))
	if err != nil {
		t.Fatal(err)
	}
	if f.Name != "Warehouse 9" || len(f.Casks) != 40 || f.Casks[0].Seasons != "bourbon" || f.Casks[0].Fill != 2 {
		t.Fatalf("got %+v", f)
	}
	last := f.Casks[39].At
	// 36 hogsheads fill a dunnage rick of three tiers of twelve; the rest start rick B
	if last.Rick != "B" || last.Floor != 1 || last.Tier != 1 || last.Position != 4 {
		t.Fatalf("last cask at %v", last)
	}
}

func TestNewLintsClean(t *testing.T) {
	path := filepath.Join(t.TempDir(), "w.json")
	r := run("new", "--store", "racked", "--climate", "islay", "--casks", "30", "--type", "barrel",
		"--per-tier", "5", "--filled", "2024-05-01", "--out", path)
	code(t, r, cli.OK)
	r = run("lint", "--on", "2025-03-01", path)
	code(t, r, cli.OK)
	contains(t, r, "nothing to look at")
	r = run("new", "--out", path)
	if r.code != cli.Failed || !strings.Contains(r.err, "already exists") {
		t.Fatalf("got %d %q", r.code, r.err)
	}
	raw, _ := os.ReadFile(path)
	if !strings.Contains(string(raw), `"store": "racked"`) {
		t.Fatal("the existing file was changed")
	}
}

func TestNewFirstFillsForUnseasonedSizes(t *testing.T) {
	r := run("new", "--type", "firkin", "--casks", "1", "--filled", "2024-05-01")
	code(t, r, cli.OK)
	if strings.Contains(r.out, "seasons") || !strings.Contains(r.out, `"fill": 1`) {
		t.Fatalf("got %s", r.out)
	}
}

func TestNewMistakes(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"new", "--name", " "}, "--name"},
		{[]string{"new", "--store", "cave"}, "--store"},
		{[]string{"new", "--climate", "mars"}, "--climate"},
		{[]string{"new", "--type", "tun"}, "--type"},
		{[]string{"new", "--strength", "x"}, "--strength"},
		{[]string{"new", "--filled", "May"}, "--filled"},
		{[]string{"new", "--casks", "-1"}, "--casks"},
		{[]string{"new", "--per-tier", "-1"}, "--per-tier"},
		{[]string{"new", "w.json"}, "takes no file"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != cli.Usage || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
	if r := run("new", "--units", "cubits"); r.code != cli.Failed {
		t.Fatalf("got %d %q", r.code, r.err)
	}
}
