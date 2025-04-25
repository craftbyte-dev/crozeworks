package stock_test

import (
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/crozeworks/stock"
	"github.com/craftbyte-dev/crozeworks/units"
	"github.com/craftbyte-dev/crozeworks/warehouse"
)

const sampled = `{"name": "x", "casks": [
  {"id": "a", "type": "barrel", "filled": "2018-01-10", "strength": "63.5%",
   "gauges": [{"date": "2022-01-10", "volume": "180 l", "strength": "62.0%"}],
   "samples": [{"date": "2020-06-01", "volume": "0.5 l"}, {"date": "2023-06-01", "volume": "2 l"},
               {"date": "2024-06-01", "volume": "0.25 l"}]},
  {"id": "b", "type": "barrel", "filled": "2018-01-10", "strength": "63.5%",
   "gauges": [{"date": "2022-01-10", "volume": "180 l", "strength": "62.0%"}]},
  {"id": "c", "type": "barrel", "filled": "2024-09-10", "strength": "63.5%"}]}`

func parseText(t *testing.T, text string) warehouse.File {
	t.Helper()
	f, err := warehouse.Parse(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestSamplesComeOffTheEstimate(t *testing.T) {
	f := parseText(t, sampled)
	a, _ := stock.Of(f, f.Casks[0], on)
	b, _ := stock.Of(f, f.Casks[1], on)
	// the 2020 sample is already in the 2022 gauge; the later two come off
	near := b.Volume - a.Volume
	if near < 2.24 || near > 2.26 {
		t.Fatalf("samples since the gauge took %v litres", near)
	}
	c := f.Casks[0]
	if c.Drawn(c.Filled, on) != 2.75 || c.Drawn(c.Gauges[0].Date, on) != 2.25 {
		t.Fatal("drawn")
	}
	if !c.LastSampled(on).Equal(time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("last sampled")
	}
	if !f.Casks[1].LastSampled(on).Equal(f.Casks[1].Filled) {
		t.Fatal("an unsampled cask was last sampled at its fill")
	}
}

func TestDue(t *testing.T) {
	f := parseText(t, sampled)
	due := stock.Due(f, on, units.Year)
	if len(due) != 1 || due[0].ID != "b" {
		t.Fatalf("got %v", due)
	}
	due = stock.Due(f, on, 0)
	if len(due) != 3 || due[0].ID != "b" {
		t.Fatalf("longest unsampled first: %v", due)
	}
}

func TestSampleMistakes(t *testing.T) {
	cask := func(samples string) string {
		return `{"name": "x", "casks": [{"id": "a", "type": "barrel", "filled": "2018-01-10", "strength": "63.5%",
		  "samples": ` + samples + `}]}`
	}
	cases := map[string]string{
		cask(`[{"date": "2017-01-01", "volume": "1 l"}]`):                                          "before the cask was filled",
		cask(`[{"date": "Jan", "volume": "1 l"}]`):                                                 "not a date",
		cask(`[{"date": "2019-01-01", "volume": "x"}]`):                                            "does not start with a number",
		cask(`[{"date": "2019-01-01", "volume": "20 l"}]`):                                         "a draw, not a sample",
		cask(`[{"date": "2019-01-01", "volume": "1 l"}, {"date": "2018-06-01", "volume": "1 l"}]`): "before the one listed above",
	}
	for text, want := range cases {
		_, err := warehouse.Parse(strings.NewReader(text))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%s\nwant %q, got %v", text, want, err)
		}
	}
}
