package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestBill(t *testing.T) {
	r := run("bill", "--cask", "hogshead", "--count", "120", "--method", "sawn")
	code(t, r, cli.OK)
	contains(t, r, "120 hogsheads of american white oak, sawn:", "stave blanks", "heading boards       960",
		"logs to cut it from", "rivets               2160", "hoop iron            1513 m", "cooper's hours")
}

func TestBillTakesTheOaksUsualWorking(t *testing.T) {
	r := run("bill", "--cask", "barrique", "--count", "10")
	code(t, r, cli.OK)
	contains(t, r, "french sessile oak, rived")
	r = run("bill", "--cask", "barrel", "--units", "us")
	code(t, r, cli.OK)
	contains(t, r, "board feet", " in long", " lb", " ft")
}

func TestBillJSON(t *testing.T) {
	r := run("bill", "--json", "--cask", "butt", "--count", "4", "--spoilage", "10%", "--boards", "6")
	code(t, r, cli.OK)
	var doc map[string]any
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["head_boards"].(float64) != 48 || doc["method"] != "rived" {
		t.Fatalf("got %v", doc)
	}
}

func TestBillMistakes(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"bill"}, "name the standard --cask"},
		{[]string{"bill", "--cask", "tun"}, "--cask"},
		{[]string{"bill", "--cask", "barrel", "--spoilage", "lots"}, "--spoilage"},
		{[]string{"bill", "--cask", "barrel", "--method", "chainsaw"}, "--method"},
		{[]string{"bill", "--cask", "barrel", "--log", "0 mm"}, "--log"},
		{[]string{"bill", "--cask", "barrel", "--units", "x"}, "--units"},
		{[]string{"bill", "--cask", "barrel", "f"}, "takes no file"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != cli.Usage || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
	if r := run("bill", "--cask", "barrel", "--count", "0"); r.code != cli.Failed {
		t.Fatalf("got %d %q", r.code, r.err)
	}
}
