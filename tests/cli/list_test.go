package cli_test

import (
	"encoding/csv"
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestListAll(t *testing.T) {
	r := run("list", "--on", "2025-03-01", kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "KB-0412", "KB-2001", "14 of 14 casks", "floor 0 rick A tier 1 place 1", "no place")
}

func TestListFilters(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"--seasons", "sherry"}, "3 of 14"},
		{[]string{"--size", "HOGSHEAD"}, "4 of 14"},
		{[]string{"--floor", "2"}, "4 of 14"},
		{[]string{"--spirit", "grain"}, "1 of 14"},
		{[]string{"--older-than", "10 years"}, "4 of 14"},
		{[]string{"--younger-than", "3 years"}, "3 of 14"},
		{[]string{"--older-than", "5 years", "--younger-than", "10 years"}, "6 of 14"},
	}
	for _, c := range cases {
		r := run(append(append([]string{"list", "--on", "2025-03-01"}, c.args...), kilnbrae)...)
		code(t, r, cli.OK)
		if !strings.Contains(r.out, c.want) {
			t.Fatalf("%v: want %q in\n%s", c.args, c.want, r.out)
		}
	}
	r := run("list", "--size", "drum", kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "no casks match")
}

func TestListSorts(t *testing.T) {
	first := func(args ...string) string {
		r := run(append(append([]string{"list", "--json", "--on", "2025-03-01"}, args...), kilnbrae)...)
		code(t, r, cli.OK)
		var rows []map[string]any
		if err := json.Unmarshal([]byte(r.out), &rows); err != nil {
			t.Fatal(err)
		}
		return rows[0]["id"].(string) + " " + rows[len(rows)-1]["id"].(string)
	}
	if got := first("--sort", "age"); got != "KB-0412 KB-2001" {
		t.Fatalf("by age %q", got)
	}
	if got := first("--sort", "strength"); !strings.HasPrefix(got, "KB-1904") {
		t.Fatalf("by strength %q", got)
	}
	if got := first("--sort", "place"); got != "KB-0412 KB-1904" {
		t.Fatalf("by place %q", got)
	}
}

func TestListCSV(t *testing.T) {
	r := run("list", "--csv", "--units", "us", "--floor", "1", "--on", "2025-03-01", kilnbrae)
	code(t, r, cli.OK)
	rows, err := csv.NewReader(strings.NewReader(r.out)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 5 || rows[0][5] != "volume_us gal" || rows[1][5] != "52.04" {
		t.Fatalf("got %v", rows)
	}
}

func TestListMistakes(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"list", "--csv", "--json", kilnbrae}, "not both"},
		{[]string{"list", "--older-than", "old", kilnbrae}, "--older-than"},
		{[]string{"list", "--younger-than", "0 days", kilnbrae}, "--younger-than"},
		{[]string{"list", "--sort", "colour", kilnbrae}, "--sort"},
		{[]string{"list", "--on", "x", kilnbrae}, "--on"},
		{[]string{"list"}, "give one warehouse file"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != cli.Usage || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
	if r := run("list", "none.json"); r.code != cli.Failed {
		t.Fatalf("got %d", r.code)
	}
}
