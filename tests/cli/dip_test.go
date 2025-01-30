package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestDipWet(t *testing.T) {
	r := run("dip", "--cask", "barrel", "--wet", "290mm")
	code(t, r, cli.OK)
	contains(t, r, "barrel on its side, wet dip 290 mm", "holds 99.8 l, 50.0% full", "ullage 99.8 l of 199.6 l")
}

func TestDipDryMatchesWet(t *testing.T) {
	a := run("dip", "--cask", "barrel", "--wet", "400mm")
	b := run("dip", "--cask", "barrel", "--dry", "180mm")
	code(t, a, cli.OK)
	code(t, b, cli.OK)
	if a.out != b.out {
		t.Fatalf("wet and dry dips disagree:\n%s\n%s", a.out, b.out)
	}
}

func TestDipStanding(t *testing.T) {
	r := run("dip", "--cask", "barrel", "--position", "head", "--wet", "414.5mm")
	code(t, r, cli.OK)
	contains(t, r, "on its head", "50.0% full")
}

func TestDipWithStrength(t *testing.T) {
	r := run("dip", "--cask", "barrel", "--wet", "580mm", "--strength", "125 proof")
	code(t, r, cli.OK)
	contains(t, r, "at 62.5% that is 124.7", "proof gallons")
	r = run("dip", "--cask", "hogshead", "--wet", "410mm", "--apparent", "62.4%", "--temperature", "14C")
	code(t, r, cli.OK)
	contains(t, r, "the reading corrects to", "points", "litres of pure alcohol")
	if !strings.Contains(r.out, "(+") {
		t.Fatalf("a cold reading corrects upwards:\n%s", r.out)
	}
}

func TestDipJSON(t *testing.T) {
	r := run("dip", "--cask", "barrel", "--wet", "290mm", "--strength", "60%", "--json")
	code(t, r, cli.OK)
	var doc map[string]any
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["full"].(float64) < 0.499 || doc["alcohol_lpa"].(float64) < 59 {
		t.Fatalf("got %v", doc)
	}
	r = run("dip", "--cask", "barrel", "--wet", "290mm", "--json")
	if strings.Contains(r.out, "alcohol") {
		t.Fatal("no strength, no alcohol")
	}
}

func TestDipMistakes(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"dip", "--cask", "barrel"}, "one of --wet or --dry"},
		{[]string{"dip", "--cask", "barrel", "--wet", "1in", "--dry", "1in"}, "one of --wet or --dry"},
		{[]string{"dip", "--cask", "barrel", "--wet", "x"}, "--wet"},
		{[]string{"dip", "--cask", "barrel", "--dry", "x"}, "--dry"},
		{[]string{"dip", "--cask", "barrel", "--wet", "1in", "--position", "hanging"}, "--position"},
		{[]string{"dip", "--cask", "barrel", "--wet", "1in", "--strength", "60%", "--apparent", "60%"}, "not both"},
		{[]string{"dip", "--cask", "barrel", "--wet", "1in", "--strength", "60%", "--temperature", "9C"}, "already at 20 C"},
		{[]string{"dip", "--cask", "barrel", "--wet", "1in", "--apparent", "60%"}, "needs the --temperature"},
		{[]string{"dip", "--cask", "barrel", "--wet", "1in", "--temperature", "9C"}, "goes with --apparent"},
		{[]string{"dip", "--cask", "barrel", "--wet", "1in", "--strength", "60"}, "--strength"},
		{[]string{"dip", "--cask", "barrel", "--wet", "1in", "--apparent", "x", "--temperature", "9C"}, "--apparent"},
		{[]string{"dip", "--cask", "barrel", "--wet", "1in", "--apparent", "60%", "--temperature", "9"}, "--temperature"},
		{[]string{"dip"}, "name a standard --cask"},
		{[]string{"dip", "--cask", "barrel", "--wet", "1in", "--units", "x"}, "--units"},
		{[]string{"dip", "--cask", "barrel", "--wet", "1in", "x.json"}, "takes no file"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != cli.Usage || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
	for _, args := range [][]string{
		{"dip", "--cask", "barrel", "--wet", "900mm"},
		{"dip", "--cask", "barrel", "--dry", "900mm"},
		{"dip", "--cask", "barrel", "--wet", "1in", "--apparent", "60%", "--temperature", "60C"},
	} {
		if r := run(args...); r.code != cli.Failed {
			t.Fatalf("%v: got %d %q", args, r.code, r.err)
		}
	}
}
