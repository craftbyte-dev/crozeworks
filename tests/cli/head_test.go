package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestHead(t *testing.T) {
	r := run("head", "--cask", "barrel")
	code(t, r, cli.OK)
	contains(t, r, "barrel head: 507.0 mm across in the croze, 27.0 mm thick",
		"set the dividers to 253.5 mm", "6 dowels", "board", "cut to")
	if strings.Count(r.out, "\n") != 10 {
		t.Fatalf("four boards:\n%s", r.out)
	}
}

func TestHeadOptions(t *testing.T) {
	r := run("head", "--cask", "hogshead", "--boards", "5", "--croze-depth", "5mm", "--head-thickness", "30mm")
	code(t, r, cli.OK)
	contains(t, r, "576.0 mm across", "30.0 mm thick", "8 dowels")
	r = run("head", "--cask", "barrel", "--units", "us")
	code(t, r, cli.OK)
	contains(t, r, "19.961 in across")
}

func TestHeadJSON(t *testing.T) {
	r := run("head", "--cask", "butt", "--boards", "6", "--json")
	code(t, r, cli.OK)
	var doc struct {
		Diameter float64          `json:"diameter_mm"`
		Dowels   int              `json:"dowels"`
		Boards   []map[string]any `json:"boards"`
	}
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Diameter != 664 || doc.Dowels != 10 || len(doc.Boards) != 6 {
		t.Fatalf("got %+v", doc)
	}
}

func TestHeadMistakes(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"head", "--cask", "barrel", "--croze-depth", "-1mm"}, "--croze-depth"},
		{[]string{"head", "--cask", "barrel", "--edge", "x"}, "--edge"},
		{[]string{"head", "--cask", "barrel", "--head-thickness", "0in"}, "--head-thickness"},
		{[]string{"head", "--cask", "barrel", "--outside"}, "inside measures"},
		{[]string{"head", "--cask", "barrel", "--units", "x"}, "--units"},
		{[]string{"head", "--cask", "barrel", "--stave", "x"}, "--stave"},
		{[]string{"head"}, "name a standard"},
		{[]string{"head", "--cask", "barrel", "x"}, "takes no file"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != cli.Usage || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
	for _, args := range [][]string{
		{"head", "--cask", "barrel", "--boards", "12"},
		{"head", "--cask", "barrel", "--edge", "40mm"},
	} {
		if r := run(args...); r.code != cli.Failed {
			t.Fatalf("%v: got %d %q", args, r.code, r.err)
		}
	}
}
