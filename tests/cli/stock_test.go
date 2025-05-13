package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestStock(t *testing.T) {
	r := run("stock", "--from", "2024-01-01", "--until", "2024-12-31", kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "Kilnbrae warehouse 3 stock book, 1 January 2024 to 31 December 2024", "opening stock",
		"casks filled               61.0 l", "samples drawn              0.2 l", "lost to the air and leaks",
		"closing stock", "losses run at")
}

func TestStockPerCask(t *testing.T) {
	r := run("stock", "--from", "2024-01-01", "--until", "2024-12-31", "--casks", kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "KB-2001", "in litres of pure alcohol")
}

func TestStockJSON(t *testing.T) {
	r := run("stock", "--json", "--casks", "--from", "2023-01-01", "--until", "2025-03-01", kilnbrae)
	code(t, r, cli.OK)
	var doc struct {
		Opening map[string]float64 `json:"opening"`
		Closing map[string]float64 `json:"closing"`
		Rate    float64            `json:"loss_rate"`
		Casks   []map[string]any   `json:"casks"`
	}
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Casks) != 14 || doc.Closing["lpa"] >= doc.Opening["lpa"]+40 || doc.Rate <= 0 {
		t.Fatalf("got %+v", doc)
	}
}

func TestStockMistakes(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"stock", kilnbrae}, "give the --from"},
		{[]string{"stock", "--from", "x", kilnbrae}, "--from"},
		{[]string{"stock", "--from", "2024-01-01", "--until", "x", kilnbrae}, "--until"},
		{[]string{"stock", "--from", "2024-01-01", "--until", "2023-01-01", kilnbrae}, "end after it starts"},
		{[]string{"stock", "--from", "2024-01-01"}, "one warehouse file"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != cli.Usage || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
	if r := run("stock", "--from", "2024-01-01", "--until", "2024-06-01", "none.json"); r.code != cli.Failed {
		t.Fatal("missing file")
	}
}
