package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestDesign(t *testing.T) {
	r := run("design", "--volume", "100l", "--like", "barrel")
	code(t, r, cli.OK)
	contains(t, r, "a cask holding 100.0 l, shaped like a barrel:", "inside 658 mm long", "outside about",
		"staves 27.0 mm thick", "cm2 for each litre")
}

func TestDesignOwnProportionsAndSpace(t *testing.T) {
	r := run("design", "--volume", "30 us gal", "--length-ratio", "1.3", "--head-ratio", "0.85", "--shape", "spindle",
		"--units", "us")
	code(t, r, cli.OK)
	contains(t, r, "30.00 us gal", "spindle", "sq in for each us gal")
	r = run("design", "--space", "1000x600 mm", "--like", "hogshead", "--json")
	code(t, r, cli.OK)
	var doc map[string]any
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["outside_length_mm"].(float64) > 1000 || doc["outside_bilge_mm"].(float64) > 600 {
		t.Fatalf("does not fit: %v", doc)
	}
}

func TestDesignMistakes(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"design"}, "give the --volume"},
		{[]string{"design", "--volume", "1l", "--space", "1x1 m"}, "not both"},
		{[]string{"design", "--volume", "x"}, "--volume"},
		{[]string{"design", "--space", "1000 mm"}, "--space"},
		{[]string{"design", "--space", "1000xa mm"}, "--space"},
		{[]string{"design", "--volume", "1l", "--like", "tun"}, "--like"},
		{[]string{"design", "--volume", "1l", "--length-ratio", "1.3"}, "both --length-ratio"},
		{[]string{"design", "--volume", "1l", "--shape", "pear"}, "--shape"},
		{[]string{"design", "--volume", "1l", "--stave", "0mm"}, "--stave"},
		{[]string{"design", "--volume", "1l", "--units", "x"}, "--units"},
		{[]string{"design", "x"}, "takes no file"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != cli.Usage || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
	for _, args := range [][]string{{"design", "--volume", "9000l"}, {"design", "--space", "100x100 mm"},
		{"design", "--volume", "100l", "--length-ratio", "9", "--head-ratio", "0.8"}} {
		if r := run(args...); r.code != cli.Failed {
			t.Fatalf("%v: got %d %q", args, r.code, r.err)
		}
	}
}
