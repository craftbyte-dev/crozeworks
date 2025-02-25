package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestEvaporateScotch(t *testing.T) {
	r := run("evaporate", "--cask", "hogshead", "--strength", "63.5%", "--fill-number", "2", "--years", "3")
	code(t, r, cli.OK)
	contains(t, r, "hogshead filled with 248.1 l at 63.5%, floor 0 of a dunnage store in north east Scotland",
		"0 days", "1 year", "3 years", "lpa")
	if strings.Contains(r.out, "soak up") {
		t.Fatal("a refill does not soak")
	}
	if strings.Count(r.out, "\n") != 6 {
		t.Fatalf("four lines of years:\n%s", r.out)
	}
}

func TestEvaporateBourbon(t *testing.T) {
	r := run("evaporate", "--cask", "barrel", "--strength", "125 proof", "--climate", "kentucky",
		"--store", "rickhouse", "--floor", "6", "--years", "4", "--units", "us")
	code(t, r, cli.OK)
	contains(t, r, "central Kentucky", "soak up about", "us gal")
}

func TestEvaporateMonthly(t *testing.T) {
	r := run("evaporate", "--cask", "quarter", "--strength", "60%", "--years", "1", "--monthly", "--month", "oct")
	code(t, r, cli.OK)
	contains(t, r, "1 month", "11 months")
}

func TestEvaporateJSON(t *testing.T) {
	r := run("evaporate", "--cask", "barrel", "--strength", "62.5%", "--years", "2", "--json",
		"--climate", "barbados", "--store", "racked", "--fill", "190 l", "--month", "7")
	code(t, r, cli.OK)
	var doc struct {
		Climate string               `json:"climate"`
		States  []map[string]float64 `json:"states"`
	}
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Climate != "barbados" || len(doc.States) != 3 || doc.States[0]["volume_l"] != 190 {
		t.Fatalf("got %+v", doc)
	}
	if doc.States[2]["volume_l"] > 170 {
		t.Fatalf("two tropical years take more: %v", doc.States[2])
	}
}

func TestEvaporateMistakes(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"evaporate", "--cask", "barrel"}, "give the --strength"},
		{[]string{"evaporate", "--cask", "barrel", "--strength", "x"}, "--strength"},
		{[]string{"evaporate", "--cask", "barrel", "--strength", "60%", "--fill", "0 l"}, "--fill"},
		{[]string{"evaporate", "--cask", "barrel", "--strength", "60%", "--years", "0"}, "--years"},
		{[]string{"evaporate", "--cask", "barrel", "--strength", "60%", "--fill-number", "0"}, "--fill-number"},
		{[]string{"evaporate", "--cask", "barrel", "--strength", "60%", "--climate", "mars"}, "--climate"},
		{[]string{"evaporate", "--cask", "barrel", "--strength", "60%", "--store", "cave"}, "--store"},
		{[]string{"evaporate", "--cask", "barrel", "--strength", "60%", "--month", "smarch"}, "is not a month"},
		{[]string{"evaporate", "--cask", "barrel", "--strength", "60%", "--month", "13"}, "is not a month"},
		{[]string{"evaporate", "--cask", "barrel", "--strength", "60%", "--floor", "40"}, "--floor"},
		{[]string{"evaporate", "--cask", "barrel", "--strength", "60%", "--units", "x"}, "--units"},
		{[]string{"evaporate", "--cask", "barrel", "--strength", "60%", "--stave", "x"}, "--stave"},
		{[]string{"evaporate", "--strength", "60%"}, "name a standard"},
		{[]string{"evaporate", "--cask", "barrel", "--strength", "60%", "f"}, "takes no file"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != cli.Usage || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
	r := run("evaporate", "--cask", "barrel", "--strength", "60%", "--fill", "300 l")
	if r.code != cli.Failed || !strings.Contains(r.err, "does not fit") {
		t.Fatalf("got %d %q", r.code, r.err)
	}
}
