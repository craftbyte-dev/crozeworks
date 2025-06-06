package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestLabelPasses(t *testing.T) {
	r := run("label", "--declared", "46%", "--measured", "46.2%", "--bottle", "70cl", "--fills", "701,699,703,700,702 ml")
	code(t, r, cli.OK)
	contains(t, r, "strength: 46.0% declared, 46.2% measured, +0.20 points off, within the 0.3 allowed",
		"fills: 5 bottles of 700 ml hold 701.0 ml on average; 0 short by more than 15.0 ml, 0 by twice it: pass")
}

func TestLabelFails(t *testing.T) {
	r := run("label", "--declared", "46%", "--apparent", "49%", "--temperature", "25C")
	code(t, r, cli.Findings)
	contains(t, r, "outside the 0.3 allowed", "declare")
	r = run("label", "--fills", "0.69,0.70,0.70,0.66 l")
	code(t, r, cli.Findings)
	contains(t, r, ": fail")
}

func TestLabelTargetAndJSON(t *testing.T) {
	r := run("label", "--fills", "701,702 ml", "--spread", "2 ml", "--json")
	code(t, r, cli.OK)
	var doc map[string]any
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["fills_ok"] != true || doc["target_l"].(float64) != 0.704 {
		t.Fatalf("got %v", doc)
	}
	r = run("label", "--fills", "701 ml", "--spread", "2 ml")
	code(t, r, cli.OK)
	contains(t, r, "set the filler to 704.0 ml")
}

func TestLabelMistakes(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"label"}, "give a --declared"},
		{[]string{"label", "--declared", "x", "--measured", "40%"}, "--declared"},
		{[]string{"label", "--declared", "40%"}, "needs the --measured"},
		{[]string{"label", "--declared", "40%", "--measured", "x"}, "--strength"},
		{[]string{"label", "--fills", "1,2"}, "--fills"},
		{[]string{"label", "--fills", "700 ml", "--bottle", "0 l"}, "--bottle"},
		{[]string{"label", "--fills", "700 ml", "--spread", "x"}, "--spread"},
		{[]string{"label", "--fills", "700 ml", "f"}, "takes no file"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != cli.Usage || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
	if r := run("label", "--fills", "20 l", "--bottle", "20 l"); r.code != cli.Failed {
		t.Fatalf("outside the table: %d", r.code)
	}
}
