package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestOakList(t *testing.T) {
	r := run("oak")
	code(t, r, cli.OK)
	contains(t, r, "american white", "Quercus alba", "sawn", "split", "leaks", "mizunara")
}

func TestOakSeason(t *testing.T) {
	r := run("oak", "--season", "--thickness", "1in")
	code(t, r, cli.OK)
	contains(t, r, "comes within two points of the weather's 15% in 12 months", "17.0%")
	r = run("oak", "--season", "--months", "36", "--json")
	code(t, r, cli.OK)
	var doc map[string]float64
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["months"] != 36 || doc["leached"] < 0.7 {
		t.Fatalf("got %v", doc)
	}
}

func TestOakLog(t *testing.T) {
	r := run("oak", "--log", "650mm", "--length", "4m", "--method", "rived")
	code(t, r, cli.OK)
	contains(t, r, "a log 650 mm across and 4000 mm long, rived", "4 bolts of", "casks at 40 blanks a cask")
	sawn := run("oak", "--log", "650mm", "--json")
	rived := run("oak", "--log", "650mm", "--method", "split", "--json")
	var a, b map[string]float64
	_ = json.Unmarshal([]byte(sawn.out), &a)
	_ = json.Unmarshal([]byte(rived.out), &b)
	if a["blanks"] <= b["blanks"] {
		t.Fatalf("sawn %v rived %v", a, b)
	}
}

func TestOakMistakes(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"oak", "--season", "--log", "1m"}, "not both"},
		{[]string{"oak", "--season", "--thickness", "x"}, "--thickness"},
		{[]string{"oak", "--log", "x"}, "--log"},
		{[]string{"oak", "--log", "1m", "--length", "x"}, "--length"},
		{[]string{"oak", "--log", "1m", "--blank", "90x32"}, "--blank"},
		{[]string{"oak", "--log", "1m", "--blank", "90xax950 mm"}, "--blank"},
		{[]string{"oak", "--log", "1m", "--method", "chainsaw"}, "--method"},
		{[]string{"oak", "--units", "x"}, "--units"},
		{[]string{"oak", "f"}, "takes no file"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != cli.Usage || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
	for _, args := range [][]string{{"oak", "--log", "100mm"}, {"oak", "--season", "--weather", "40"}} {
		if r := run(args...); r.code != cli.Failed {
			t.Fatalf("%v: got %d %q", args, r.code, r.err)
		}
	}
}
