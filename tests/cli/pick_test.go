package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestPick(t *testing.T) {
	r := run("pick", "--volume", "600l", "--age", "10y", "--band", "58%, 61%", "--on", "2025-03-01", kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "casks vat to", "stating 1", "within 58.0% to 61.0%")
	if strings.Contains(r.out, "KB-1020") {
		t.Fatal("a cask under ten years was picked")
	}
}

func TestPickShortAndNone(t *testing.T) {
	r := run("pick", "--volume", "9000l", "--on", "2025-03-01", kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "short of the 9000.0 l wanted")
	r = run("pick", "--volume", "100l", "--age", "30y", "--on", "2025-03-01", kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "no cask is 30 years old")
	r = run("pick", "--volume", "100l", "--band", "90%, 95%", "--on", "2025-03-01", kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "no choice of these casks falls within")
}

func TestPickJSON(t *testing.T) {
	r := run("pick", "--json", "--volume", "40 us gal", "--age", "5y", "--most", "1", "--on", "2025-03-01", hollowFork)
	code(t, r, cli.OK)
	var doc map[string]any
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc["casks"].([]any)) != 1 || doc["short"] != false {
		t.Fatalf("got %v", doc)
	}
}

func TestPickMistakes(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"pick", kilnbrae}, "--volume"},
		{[]string{"pick", "--volume", "1l", "--age", "old", kilnbrae}, "--age"},
		{[]string{"pick", "--volume", "1l", "--band", "58%", kilnbrae}, "--band"},
		{[]string{"pick", "--volume", "1l", "--band", "x, 60%", kilnbrae}, "--band"},
		{[]string{"pick", "--volume", "1l", "--band", "58%, x", kilnbrae}, "--band"},
		{[]string{"pick", "--volume", "1l", "--band", "61%, 58%", kilnbrae}, "low strength comes first"},
		{[]string{"pick", "--volume", "1l", "--most", "-1", kilnbrae}, "--most"},
		{[]string{"pick", "--volume", "1l", "--on", "x", kilnbrae}, "--on"},
		{[]string{"pick", "--volume", "1l"}, "one warehouse file"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != cli.Usage || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
	if r := run("pick", "--volume", "1l", "none.json"); r.code != cli.Failed {
		t.Fatal("missing file")
	}
}
