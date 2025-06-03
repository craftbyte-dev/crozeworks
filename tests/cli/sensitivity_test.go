package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestSensitivity(t *testing.T) {
	r := run("sensitivity", "--cask", "barrel", "--temps", "5,15,25 C", "--humidity", "50,70,90")
	code(t, r, cli.OK)
	contains(t, r, "a year in a refill barrel of spirit at 63.5%", "share of the volume lost:", "air   50%   70%   90%",
		"change in strength, points:", "the strength holds at")
}

func TestSensitivityJSON(t *testing.T) {
	r := run("sensitivity", "--json", "--cask", "quarter", "--temps", "10,20 C", "--humidity", "60,80")
	code(t, r, cli.OK)
	var doc struct {
		Cells []map[string]float64 `json:"cells"`
	}
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Cells) != 4 || doc.Cells[0]["loss"] <= 0 {
		t.Fatalf("got %+v", doc)
	}
}

func TestSensitivityMistakes(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"sensitivity", "--cask", "barrel", "--strength", "x"}, "--strength"},
		{[]string{"sensitivity", "--cask", "barrel", "--temps", "x C"}, "--temps"},
		{[]string{"sensitivity", "--cask", "barrel", "--humidity", "50,120"}, "--humidity"},
		{[]string{"sensitivity", "--cask", "barrel", "--humidity", "damp"}, "--humidity"},
		{[]string{"sensitivity", "--cask", "barrel", "--units", "x"}, "--units"},
		{[]string{"sensitivity", "--cask", "barrel", "--stave", "x"}, "--stave"},
		{[]string{"sensitivity"}, "name a standard"},
		{[]string{"sensitivity", "--cask", "barrel", "f"}, "takes no file"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != cli.Usage || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
