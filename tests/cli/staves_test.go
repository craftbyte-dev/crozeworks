package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestStavesEven(t *testing.T) {
	r := run("staves", "--cask", "barrel")
	code(t, r, cli.OK)
	contains(t, r, "barrel: 32 staves 27.0 mm thick", "ring 1992 mm round at the bilge", "84.38 degrees",
		"easy, bends over", "litres of oak", "each 62.1 mm at the bilge")
	r = run("staves", "--cask", "barrel", "--count", "30", "--stave", "1in")
	code(t, r, cli.OK)
	contains(t, r, "30 staves 25.4 mm thick", "84.00 degrees")
}

func TestStavesFitWidths(t *testing.T) {
	r := run("staves", "--cask", "barrel", "--widths", "62,71,58,80,66,74,69,77,60,72 mm")
	code(t, r, cli.OK)
	contains(t, r, "cut to close", "stave", "croze")
	if strings.Count(r.out, "cut to close") != 1 {
		t.Fatalf("one stave closes the ring:\n%s", r.out)
	}
}

func TestStavesHardBend(t *testing.T) {
	r := run("staves", "--cask", "firkin", "--stave", "35mm")
	code(t, r, cli.OK)
	contains(t, r, "hard, steam the staves")
}

func TestStavesJSON(t *testing.T) {
	r := run("staves", "--cask", "hogshead", "--json")
	code(t, r, cli.OK)
	var doc struct {
		Count  int              `json:"count"`
		Grade  string           `json:"grade"`
		Staves []map[string]any `json:"staves"`
	}
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Count != len(doc.Staves) || doc.Grade != "easy" || doc.Count < 30 {
		t.Fatalf("got %+v", doc)
	}
}

func TestStavesInches(t *testing.T) {
	r := run("staves", "--cask", "barrel", "--units", "us")
	code(t, r, cli.OK)
	contains(t, r, "1.063 in thick", "in at the croze")
}

func TestStavesMistakes(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"staves", "--cask", "barrel", "--count", "30", "--widths", "60mm"}, "not both"},
		{[]string{"staves", "--cask", "barrel", "--widths", "60,,70mm"}, "item 2 of the list is empty"},
		{[]string{"staves", "--cask", "barrel", "--widths", "60,70"}, "item 1"},
		{[]string{"staves", "--cask", "barrel", "--ends", "-1mm"}, "--ends"},
		{[]string{"staves", "--cask", "barrel", "--narrowest", "x"}, "--narrowest"},
		{[]string{"staves", "--cask", "barrel", "--stave", "0mm"}, "--stave"},
		{[]string{"staves", "--cask", "barrel", "--units", "x"}, "--units"},
		{[]string{"staves"}, "name a standard"},
		{[]string{"staves", "--cask", "barrel", "f.txt"}, "takes no file"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != cli.Usage || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
	r := run("staves", "--cask", "barrel", "--count", "5")
	if r.code != cli.Failed || !strings.Contains(r.err, "not a cask") {
		t.Fatalf("got %d %q", r.code, r.err)
	}
}
