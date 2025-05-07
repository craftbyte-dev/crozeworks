package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestHistory(t *testing.T) {
	r := run("history", "--from", "2019-01-01", "--until", "2022-12-31", hollowFork)
	code(t, r, cli.OK)
	contains(t, r, "2019-04-15  C-19-0101  filled", "into a new barrel", "2022-05-02  C-19-0102  moved",
		"from floor 1 rick 8 tier 2 place 5 to floor 6 rick 1 tier 1 place 2")
	if strings.Contains(r.out, "2023-") {
		t.Fatal("events after the end date")
	}
}

func TestHistoryOfOneCask(t *testing.T) {
	r := run("history", "--cask", "kb-0688", kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "filled", "gauged", "sampled")
	if strings.Count(strings.TrimSpace(r.out), "\n") != 4 {
		t.Fatalf("a header and four events:\n%s", r.out)
	}
}

func TestHistoryKinds(t *testing.T) {
	r := run("history", "--kind", "gauged, sampled", "--json", kilnbrae)
	code(t, r, cli.OK)
	var rows []map[string]string
	if err := json.Unmarshal([]byte(r.out), &rows); err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if row["kind"] != "gauged" && row["kind"] != "sampled" {
			t.Fatalf("kept %v", row)
		}
	}
	if len(rows) != 9 {
		t.Fatalf("six gauges and three samples, got %d", len(rows))
	}
	r = run("history", "--from", "2030-01-01", kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "nothing happened then")
}

func TestHistoryMistakes(t *testing.T) {
	for _, args := range [][]string{{"history"}, {"history", "--from", "x", kilnbrae}, {"history", "--until", "x", kilnbrae},
		{"history", "--kind", "painted", kilnbrae}} {
		if r := run(args...); r.code != cli.Usage {
			t.Fatalf("%v: got %d %q", args, r.code, r.err)
		}
	}
	if r := run("history", "--cask", "KB-9", kilnbrae); r.code != cli.Failed || !strings.Contains(r.err, "no cask") {
		t.Fatalf("got %d %q", r.code, r.err)
	}
	if r := run("history", "none.json"); r.code != cli.Failed {
		t.Fatal("missing file")
	}
}
