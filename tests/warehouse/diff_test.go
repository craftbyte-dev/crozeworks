package warehouse_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/warehouse"
)

const before = `{"name": "W", "casks": [
  {"id": "a", "type": "barrel", "filled": "2018-01-10", "strength": "63.5%", "at": {"floor": 0, "rick": "A", "tier": 1, "position": 1}},
  {"id": "b", "type": "barrel", "filled": "2018-01-10", "strength": "63.5%",
   "gauges": [{"date": "2020-01-10", "volume": "190 l"}]},
  {"id": "c", "type": "hogshead", "filled": "2019-01-10", "strength": "63.5%"}]}`

const after = `{"name": "W", "casks": [
  {"id": "a", "type": "barrel", "filled": "2018-01-10", "strength": "63.5%", "at": {"floor": 1, "rick": "B", "tier": 2, "position": 3}},
  {"id": "b", "type": "barrel", "filled": "2018-01-10", "strength": "64.0%",
   "gauges": [{"date": "2020-01-10", "volume": "190 l"}, {"date": "2024-01-10", "volume": "175 l"}],
   "samples": [{"date": "2024-02-01", "volume": "0.2 l"}]},
  {"id": "d", "type": "butt", "filled": "2024-05-01", "strength": "63.5%", "fill": 2, "seasons": "sherry"}]}`

func TestDiff(t *testing.T) {
	changes := warehouse.Diff(parse(t, before), parse(t, after))
	var lines []string
	for _, c := range changes {
		lines = append(lines, c.Kind+" "+c.Cask+": "+c.What)
	}
	got := strings.Join(lines, "\n")
	want := strings.Join([]string{
		"added d: a butt filled 2024-05-01",
		"removed c: the hogshead filled 2019-01-10",
		"moved a: from floor 0 rick A tier 1 place 1 to floor 1 rick B tier 2 place 3",
		"gauged b: 175.0 l on 2024-01-10",
		"sampled b: 0.20 l on 2024-02-01",
		"changed b: strength 63.5% to 64.0%",
	}, "\n")
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

func TestDiffOfTheSameFileIsEmpty(t *testing.T) {
	f := parse(t, before)
	if d := warehouse.Diff(f, f); len(d) != 0 {
		t.Fatalf("got %v", d)
	}
}

func TestDiffDroppedGaugesAndCorrections(t *testing.T) {
	b := parse(t, after)
	a := parse(t, strings.Replace(strings.Replace(after, `, {"date": "2024-01-10", "volume": "175 l"}`, "", 1),
		`"type": "butt", "filled": "2024-05-01"`, `"type": "puncheon", "filled": "2024-05-02"`, 1))
	var lines []string
	for _, c := range warehouse.Diff(b, a) {
		lines = append(lines, c.Kind+" "+c.Cask+": "+c.What)
	}
	got := strings.Join(lines, "\n")
	for _, want := range []string{"changed b: 1 gauges dropped", "changed d: size butt to puncheon",
		"changed d: filled 2024-05-01 to 2024-05-02", "changed d: fill 494.5 l to 495.9 l"} {
		if !strings.Contains(got, want) {
			t.Fatalf("lacks %q in\n%s", want, got)
		}
	}
}
