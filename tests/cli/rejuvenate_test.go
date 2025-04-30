package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestRejuvenate(t *testing.T) {
	r := run("rejuvenate", "--cask", "hogshead", "--fill-number", "4", "--seasons", "bourbon", "--years", "8")
	code(t, r, cli.OK)
	contains(t, r, "hogshead of american white oak on its fill 4, followed 8 years at 63.5%", "as it is", "toast",
		"rechar", "str", "holds more", "23.0 mm")
}

func TestRejuvenateOneTreatment(t *testing.T) {
	r := run("rejuvenate", "--cask", "butt", "--fill-number", "3", "--seasons", "sherry", "--treatment", "rechar")
	code(t, r, cli.OK)
	if strings.Contains(r.out, "str") || !strings.Contains(r.out, "rechar") {
		t.Fatalf("got %s", r.out)
	}
}

func TestRejuvenateJSON(t *testing.T) {
	r := run("rejuvenate", "--cask", "barrel", "--fill-number", "4", "--seasons", "bourbon", "--json")
	code(t, r, cli.OK)
	var doc struct {
		Outcomes []map[string]any `json:"outcomes"`
	}
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Outcomes) != 4 {
		t.Fatalf("got %+v", doc)
	}
	as, str := doc.Outcomes[0], doc.Outcomes[3]
	if str["name"] != "str" || str["colour"].(float64) <= as["colour"].(float64) || str["gain_l"].(float64) <= 0 {
		t.Fatalf("got %v and %v", as, str)
	}
	if as["gain_l"].(float64) != 0 || str["stave_mm"].(float64) != 23 {
		t.Fatalf("got %v and %v", as, str)
	}
}

func TestRejuvenateMistakes(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"rejuvenate", "--cask", "barrel", "--fill-number", "3", "--seasons", "bourbon", "--treatment", "paint"}, "--treatment"},
		{[]string{"rejuvenate", "--cask", "barrel", "--fill-number", "3", "--seasons", "bourbon", "--strength", "x"}, "--strength"},
		{[]string{"rejuvenate", "--cask", "barrel", "--fill-number", "3", "--seasons", "bourbon", "--years", "0"}, "--years"},
		{[]string{"rejuvenate", "--cask", "barrel", "--climate", "x"}, "--climate"},
		{[]string{"rejuvenate", "--cask", "barrel", "--oak", "teak"}, "--oak"},
		{[]string{"rejuvenate", "--cask", "barrel", "--units", "x"}, "--units"},
		{[]string{"rejuvenate", "--cask", "barrel", "--stave", "x"}, "--stave"},
		{[]string{"rejuvenate"}, "name a standard"},
		{[]string{"rejuvenate", "--cask", "barrel", "f"}, "takes no file"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != cli.Usage || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
	if r := run("rejuvenate", "--cask", "barrel", "--strength", "95%"); r.code != cli.Failed {
		t.Fatalf("got %d %q", r.code, r.err)
	}
}
