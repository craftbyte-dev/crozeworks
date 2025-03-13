package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestDutyOnAVolume(t *testing.T) {
	r := run("duty", "--rate", "32.79", "--per", "lpa", "--currency", "GBP", "--volume", "70 l", "--strength", "40%")
	code(t, r, cli.OK)
	contains(t, r, "70.0 l at 40.0% is 28.00 litres of pure alcohol", "duty 918.12 GBP")
}

func TestDutyTiered(t *testing.T) {
	r := run("duty", "--scheme", "us-federal", "--volume", "200 us gal", "--strength", "100 proof", "--already", "99900")
	code(t, r, cli.OK)
	contains(t, r, "200.00 proof gallons", "tier 1: 100.00 at 270.00 USD", "tier 2: 100.00 at 1334.00 USD",
		"duty 1604.00 USD")
}

func TestDutyOnAWarehouse(t *testing.T) {
	r := run("duty", "--rate", "32.79", "--currency", "GBP", "--on", "2025-03-01", kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "duty held in Kilnbrae warehouse 3 on 1 March 2025", "gauge 2019-11-21", "fill",
		"14 casks", "GBP if all left bond at once")
	r = run("duty", "--rate", "32.79", "--on", "2016-01-01", kilnbrae)
	code(t, r, cli.OK)
	contains(t, r, "7 casks")
	if strings.Contains(r.out, "GBP") {
		t.Fatal("no currency was given")
	}
}

func TestDutyJSON(t *testing.T) {
	r := run("duty", "--rate", "10", "--json", "--on", "2025-03-01", kilnbrae)
	code(t, r, cli.OK)
	var doc struct {
		Amount float64          `json:"amount"`
		Duty   float64          `json:"duty"`
		Casks  []map[string]any `json:"casks"`
	}
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Casks) != 14 || doc.Duty-doc.Amount*10 > 0.1 || doc.Amount*10-doc.Duty > 0.1 {
		t.Fatalf("got %+v", doc)
	}
	r = run("duty", "--scheme", "us-federal-flat", "--volume", "1 us gal", "--strength", "50%", "--json")
	code(t, r, cli.OK)
	if !strings.Contains(r.out, `"duty": 13.5`) {
		t.Fatalf("got %s", r.out)
	}
}

func TestDutyMistakes(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"duty", "--volume", "1l", "--strength", "40%"}, "give a --scheme or a --rate"},
		{[]string{"duty", "--scheme", "us-federal", "--rate", "3", kilnbrae}, "not both"},
		{[]string{"duty", "--scheme", "moon", kilnbrae}, "--scheme"},
		{[]string{"duty", "--rate", "3", "--per", "bottle", kilnbrae}, "--per"},
		{[]string{"duty", "--rate", "-3", kilnbrae}, "--rate"},
		{[]string{"duty", "--rate", "3", "--already", "-1", kilnbrae}, "--already"},
		{[]string{"duty", "--rate", "3", "--volume", "1l", "--strength", "40%", kilnbrae}, "not both"},
		{[]string{"duty", "--rate", "3", "--volume", "x", "--strength", "40%"}, "--volume"},
		{[]string{"duty", "--rate", "3", "--volume", "1l", "--strength", "x"}, "--strength"},
		{[]string{"duty", "--rate", "3"}, "one warehouse file"},
		{[]string{"duty", "--rate", "3", "--on", "x", kilnbrae}, "--on"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != cli.Usage || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
	if r := run("duty", "--rate", "3", "none.json"); r.code != cli.Failed {
		t.Fatalf("got %d", r.code)
	}
}
