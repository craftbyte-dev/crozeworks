package lint_test

import (
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/crozeworks/lint"
	"github.com/craftbyte-dev/crozeworks/warehouse"
)

var on = time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)

func parse(t *testing.T, text string) warehouse.File {
	t.Helper()
	f, err := warehouse.Parse(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func messages(fs []lint.Finding) string {
	var b strings.Builder
	for _, f := range fs {
		b.WriteString(f.Level.String() + " " + f.Cask + ": " + f.Message + "\n")
	}
	return b.String()
}

func TestCleanFileHasNoFindings(t *testing.T) {
	f := parse(t, `{"name": "Clean", "casks": [
	  {"id": "a", "type": "hogshead", "filled": "2022-01-10", "strength": "63.5%", "fill": 2, "seasons": "bourbon",
	   "at": {"floor": 0, "rick": "A", "tier": 1, "position": 1}}]}`)
	if got := lint.Check(f, on, lint.DefaultRules); len(got) != 0 {
		t.Fatalf("got %s", messages(got))
	}
}

func TestEveryCheck(t *testing.T) {
	f := parse(t, `{"name": "Untidy", "store": "dunnage", "casks": [
	  {"id": "red", "type": "barrel", "filled": "2022-01-10", "strength": "63.5%", "oak": "red",
	   "at": {"floor": 0, "rick": "A", "tier": 1, "position": 1}},
	  {"id": "strong", "type": "barrel", "filled": "2022-01-10", "strength": "80%",
	   "at": {"floor": 0, "rick": "A", "tier": 1, "position": 2}},
	  {"id": "weak", "type": "barrel", "filled": "2022-01-10", "strength": "45%", "volume": "150 l",
	   "at": {"floor": 0, "rick": "A", "tier": 1, "position": 3}},
	  {"id": "tired", "type": "barrel", "filled": "2022-01-10", "strength": "63.5%", "fill": 6, "seasons": "port",
	   "at": {"floor": 0, "rick": "A", "tier": 5, "position": 1}},
	  {"id": "old", "type": "barrel", "filled": "2010-01-10", "strength": "63.5%",
	   "gauges": [{"date": "2012-01-10", "volume": "180 l", "strength": "64.0%"},
	              {"date": "2014-01-10", "volume": "185 l"}]},
	  {"id": "later", "type": "barrel", "filled": "2030-01-10", "strength": "63.5%",
	   "at": {"floor": 0, "rick": "B", "tier": 1, "position": 1}}
	]}`)
	got := messages(lint.Check(f, on, lint.DefaultRules))
	for _, want := range []string{
		"warning red: red oak will not hold spirit",
		"note strong: filled at 80.0%, stronger than usual",
		"note weak: filled at 45.0%, weaker than usual",
		"note weak: filled to 75% of the barrel",
		"note tired: on its fill 6",
		"note tired: a barrel that held port is unusual",
		"warning tired: on tier 5 of a dunnage store, which stacks 3 high",
		"note old: not gauged for 11 years",
		"warning old: gauged at 185.0 l on 2014-01-10, more than the 180.0 l before",
		"note old: strength rose to 64.0% by 2012-01-10",
		"note : 1 casks have no place",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("lacks %q in\n%s", want, got)
		}
	}
	if strings.Contains(got, "later:") {
		t.Fatal("a cask filled after the date is not judged on its gauging")
	}
	first := lint.Check(f, on, lint.DefaultRules)[0]
	if first.Level != lint.Warning {
		t.Fatal("warnings come first")
	}
	if n := lint.Warnings(lint.Check(f, on, lint.DefaultRules)); n != 3 {
		t.Fatalf("%d warnings", n)
	}
}

func TestGaugesAfterTheDateAreLeftOut(t *testing.T) {
	f := parse(t, `{"name": "x", "casks": [{"id": "a", "type": "barrel", "filled": "2021-01-10", "strength": "63.5%",
	  "at": {"floor": 0, "rick": "A", "tier": 1, "position": 1},
	  "gauges": [{"date": "2026-01-10", "volume": "199 l"}]}]}`)
	if got := lint.Check(f, on, lint.DefaultRules); len(got) != 0 {
		t.Fatalf("got %s", messages(got))
	}
}

func TestTheExampleKeepsItsFindings(t *testing.T) {
	f, err := warehouse.Load("../../examples/kilnbrae.json")
	if err != nil {
		t.Fatal(err)
	}
	got := lint.Check(f, on, lint.DefaultRules)
	if lint.Warnings(got) != 0 {
		t.Fatalf("the example has no warnings: %s", messages(got))
	}
	if !strings.Contains(messages(got), "1 casks have no place") {
		t.Fatalf("got %s", messages(got))
	}
}
