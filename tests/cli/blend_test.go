package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestBlendParts(t *testing.T) {
	r := run("blend", "--part", "old butt, 409 l, 60.1%, 15 years", "--part", "young hogshead, 230 l, 61.9%, 8 years")
	code(t, r, cli.OK)
	contains(t, r, "old butt", "young hogshead", "vatted: 639.0 l at 60.7%", "lost to the shrink of mixing",
		"may state 8 years")
}

func TestBlendCasks(t *testing.T) {
	r := run("blend", "--casks", "KB-0412,KB-0688, KB-1020", "--on", "2025-03-01", kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "KB-0412", "409.0 l", "60.1%", "may state 9 years 11 months")
	r = run("blend", "--casks", "KB-0689", "--on", "2025-03-01", kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "245.0 l", "63.5%")
}

func TestBlendJSON(t *testing.T) {
	r := run("blend", "--json", "--part", "a, 100 l, 90%", "--part", "water, 100 l, 0%")
	code(t, r, cli.OK)
	var doc map[string]float64
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["alcohol_lpa"] != 90 || doc["shrink_l"] < 2 || doc["parts"] != 2 {
		t.Fatalf("got %v", doc)
	}
}

func TestBlendMistakes(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"blend"}, "give the parts"},
		{[]string{"blend", "--part", "a, 1 l, 50%", "--casks", "x", kilnbrae}, "not both"},
		{[]string{"blend", "--part", "a, 1 l, 50%", kilnbrae}, "takes no warehouse file"},
		{[]string{"blend", "--part", "a, 1 l"}, "a name, a volume, a strength"},
		{[]string{"blend", "--part", "a, x, 50%"}, "--part"},
		{[]string{"blend", "--part", "a, 1 l, x"}, "--part"},
		{[]string{"blend", "--part", "a, 1 l, 50%, old"}, "--part"},
		{[]string{"blend", "--casks", "KB-0412"}, "needs one warehouse file"},
		{[]string{"blend", "--casks", "KB-0412", "--on", "x", kilnbrae}, "--on"},
		{[]string{"blend", "--part", "a, 1 l, 50%", "--units", "x"}, "--units"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != cli.Usage || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"blend", "--casks", "KB-9999", kilnbrae}, `no cask "KB-9999"`},
		{[]string{"blend", "--casks", "KB-2001", "--on", "2020-01-01", kilnbrae}, "not filled until"},
		{[]string{"blend", "--casks", "KB-2001", "none.json"}, "could not read"},
	} {
		r := run(c.args...)
		if r.code != cli.Failed || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
}
