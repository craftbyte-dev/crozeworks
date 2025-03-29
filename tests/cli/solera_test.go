package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestSolera(t *testing.T) {
	r := run("solera", "--scales", "4", "--butts", "60", "--share", "1/4", "--sacas", "3", "--years", "40", "--every", "5")
	code(t, r, cli.OK)
	contains(t, r, "a solera of 4 scales of 60 butts", "drawn 25.0% 3 times a year",
		"settles to wine of about 6 years 4 months drawn", "with the losses it settles at 5 years 10 months, within two percent from saca",
		"year", "drawn age", "oldest hundredth")
	if n := strings.Count(r.out, " y\n"); n != 8 {
		t.Fatalf("a line every five years for forty: %d\n%s", n, r.out)
	}
}

func TestSoleraNotSettled(t *testing.T) {
	r := run("solera", "--years", "3", "--share", "10%")
	code(t, r, cli.OK)
	contains(t, r, "not yet settled")
}

func TestSoleraJSON(t *testing.T) {
	r := run("solera", "--json", "--loss", "0", "--new-age", "0 days", "--years", "60")
	code(t, r, cli.OK)
	var doc struct {
		Steady  float64          `json:"steady_age_years"`
		Settled int              `json:"settled_saca"`
		Years   []map[string]any `json:"years"`
	}
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Steady != 9 || doc.Settled == 0 || len(doc.Years) != 60 {
		t.Fatalf("got %+v", doc)
	}
	last := doc.Years[59]["drawn_age_years"].(float64)
	if last < 8.9 || last > 9.1 {
		t.Fatalf("drawn age %v", last)
	}
}

func TestSoleraMistakes(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"solera", "--cask", "tun"}, "--cask"},
		{[]string{"solera", "--fill", "7/6"}, "--fill"},
		{[]string{"solera", "--share", "a third"}, "--share"},
		{[]string{"solera", "--share", "1/0"}, "--share"},
		{[]string{"solera", "--loss", "x%"}, "--loss"},
		{[]string{"solera", "--new-age", "old"}, "--new-age"},
		{[]string{"solera", "--butts", "0"}, "--butts"},
		{[]string{"solera", "--every", "0"}, "--every"},
		{[]string{"solera", "--units", "x"}, "--units"},
		{[]string{"solera", "x"}, "takes no file"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != cli.Usage || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
	r := run("solera", "--share", "0.9")
	if r.code != cli.Failed || !strings.Contains(r.err, "at most half") {
		t.Fatalf("got %d %q", r.code, r.err)
	}
}
