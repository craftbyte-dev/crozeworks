package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestStrengthOnEveryScale(t *testing.T) {
	r := run("strength", "11", "o.p.")
	code(t, r, cli.OK)
	contains(t, r, "63.4% by volume", "126.9 us proof, 111.0 uk proof", "11.0 o.p. in the old British way",
		"by weight", "kg/m3 at 20.0 C")
	r = run("strength", "40%")
	code(t, r, cli.OK)
	contains(t, r, "80.0 us proof", "30.0 u.p.")
}

func TestStrengthDensityAtATemperature(t *testing.T) {
	cold := run("strength", "60%", "--at", "5C")
	warm := run("strength", "60%", "--at", "30C")
	code(t, cold, cli.OK)
	code(t, warm, cli.OK)
	if cold.out == warm.out || !strings.Contains(cold.out, "at 5.0 C") {
		t.Fatalf("got\n%s\n%s", cold.out, warm.out)
	}
}

func TestStrengthCorrectsAReading(t *testing.T) {
	r := run("strength", "--apparent", "66%", "--temperature", "28C")
	code(t, r, cli.OK)
	contains(t, r, "the reading of 66.0% corrects by -")
}

func TestStrengthJSON(t *testing.T) {
	r := run("strength", "100", "proof", "--json")
	code(t, r, cli.OK)
	var doc map[string]float64
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["abv"] != 0.5 || doc["us_proof"] != 100 || doc["density_at_c"] != 20 {
		t.Fatalf("got %v", doc)
	}
	r = run("strength", "--apparent", "50%", "--temperature", "10C", "--json")
	code(t, r, cli.OK)
	if !strings.Contains(r.out, "reading_offset") {
		t.Fatal("offset missing")
	}
}

func TestStrengthMistakes(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"strength"}, "give a strength"},
		{[]string{"strength", "40%", "--apparent", "40%"}, "not both"},
		{[]string{"strength", "40%", "--temperature", "9C"}, "goes with --apparent"},
		{[]string{"strength", "forty"}, "does not start with a number"},
		{[]string{"strength", "40%", "--at", "9"}, "--at"},
		{[]string{"strength", "--apparent", "40%"}, "needs the --temperature"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != cli.Usage || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
	r := run("strength", "40%", "--at", "80C")
	if r.code != cli.Failed || !strings.Contains(r.err, "outside") {
		t.Fatalf("got %d %q", r.code, r.err)
	}
}
