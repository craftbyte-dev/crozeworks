package warehouse_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/crozeworks/warehouse"
)

const small = `{
  "name": "Warehouse 4",
  "climate": "islay",
  "store": "dunnage",
  "casks": [
    {"id": "4-001", "type": "hogshead", "filled": "2014-03-12", "strength": "63.5%", "volume": "245 l",
     "fill": 2, "seasons": "bourbon", "spirit": "peated malt"},
    {"id": "4-002", "type": "butt", "filled": "2016-11-02", "strength": "63.5%", "fill": 2, "seasons": "sherry"},
    {"id": "4-003", "type": "barrel", "filled": "2019-06-30", "strength": "125 proof"}
  ]
}`

func parse(t *testing.T, text string) warehouse.File {
	t.Helper()
	f, err := warehouse.Parse(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestParse(t *testing.T) {
	f := parse(t, small)
	if f.Name != "Warehouse 4" || f.Climate.Name != "islay" || f.Store.Name != "dunnage" || f.Floors != 3 {
		t.Fatalf("got %+v", f)
	}
	if len(f.Casks) != 3 {
		t.Fatalf("got %d casks", len(f.Casks))
	}
	h := f.Casks[0]
	if h.Type.Name != "hogshead" || h.Volume != 245 || h.Oak.Name != "american white" ||
		h.Finish.String() != "char 3" || h.Fill != 2 || h.Seasons != "bourbon" || h.Spirit != "peated malt" {
		t.Fatalf("hogshead %+v", h)
	}
	b := f.Casks[1]
	if b.Oak.Name != "spanish european" || b.Finish.String() != "medium toast" {
		t.Fatalf("butt takes its usual oak and a toast: %+v", b)
	}
	if b.Volume < 494 || b.Volume > 495 {
		t.Fatalf("an unstated fill is the cask less one percent: %v", b.Volume)
	}
	n := f.Casks[2]
	if n.Fill != 1 || n.Seasons != "none" || n.Strength != 0.625 {
		t.Fatalf("barrel %+v", n)
	}
	on, _ := time.Parse(warehouse.DateLayout, "2015-03-12")
	if h.Age(on) != 365 {
		t.Fatalf("age %v", h.Age(on))
	}
}

func TestDefaults(t *testing.T) {
	f := parse(t, `{"name": "Bare", "casks": []}`)
	if f.Climate.Name != "speyside" || f.Store.Name != "dunnage" || f.Units.Name != "si" {
		t.Fatalf("got %+v", f)
	}
	f = parse(t, `{"name": "Tall", "store": "rickhouse", "units": "us"}`)
	if f.Floors != 7 || f.Units.Name != "us" {
		t.Fatalf("got %+v", f)
	}
}

func TestParseRefusesMistakes(t *testing.T) {
	cases := map[string]string{
		``:                                 "empty",
		`{"name": "x",}`:                   "not JSON at byte",
		`{"name": "x"} {}`:                 "more after",
		`{"name": 4}`:                      "name should be a string",
		`{"name": "x", "colour": "red"}`:   `unknown field "colour"`,
		`{"name": " "}`:                    "needs a name",
		`{"name": "x", "units": "cubits"}`: "not si, us or imperial",
		`{"name": "x", "climate": "mars"}`: "no climate",
		`{"name": "x", "store": "cave"}`:   "no kind of warehouse",
		`{"name": "x", "floors": 20}`:      "give 1 to 12",
		`{"name": "x", "casks": [{"type": "barrel"}]}`:                                                                            "cask number 1: needs an id",
		`{"name": "x", "casks": [{"id": "a", "type": "tun"}]}`:                                                                    "cask a: no standard cask",
		`{"name": "x", "casks": [{"id": "a", "type": "barrel"}]}`:                                                                 "needs the date",
		`{"name": "x", "casks": [{"id": "a", "type": "barrel", "filled": "12/3/2014"}]}`:                                          "not a date",
		`{"name": "x", "casks": [{"id": "a", "type": "barrel", "filled": "2014-03-12"}]}`:                                         "needs the strength",
		`{"name": "x", "casks": [{"id": "a", "type": "barrel", "filled": "2014-03-12", "strength": "x"}]}`:                        "not a strength",
		`{"name": "x", "casks": [{"id": "a", "type": "barrel", "filled": "2014-03-12", "strength": "60%", "volume": "250 l"}]}`:   "does not fit",
		`{"name": "x", "casks": [{"id": "a", "type": "barrel", "filled": "2014-03-12", "strength": "60%", "volume": "-1 l"}]}`:    "more than zero",
		`{"name": "x", "casks": [{"id": "a", "type": "barrel", "filled": "2014-03-12", "strength": "60%", "oak": "teak"}]}`:       "no cask wood",
		`{"name": "x", "casks": [{"id": "a", "type": "barrel", "filled": "2014-03-12", "strength": "60%", "finish": "burnt"}]}`:   "no toast or char",
		`{"name": "x", "casks": [{"id": "a", "type": "barrel", "filled": "2014-03-12", "strength": "60%", "fill": 12}]}`:          "fill 12",
		`{"name": "x", "casks": [{"id": "a", "type": "barrel", "filled": "2014-03-12", "strength": "60%", "seasons": "sherry"}]}`: "first fill cannot",
		`{"name": "x", "casks": [{"id": "a", "type": "barrel", "filled": "2014-03-12", "strength": "60%"},
		  {"id": "a", "type": "barrel", "filled": "2014-03-12", "strength": "60%"}]}`: "listed twice",
	}
	for text, want := range cases {
		_, err := warehouse.Parse(strings.NewReader(text))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%s\nwant %q, got %v", text, want, err)
		}
	}
}

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "w.json")
	if err := os.WriteFile(path, []byte(small), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := warehouse.Load(path)
	if err != nil || len(f.Casks) != 3 {
		t.Fatalf("got %v %v", f, err)
	}
	if _, err := warehouse.Load(filepath.Join(dir, "none.json")); err == nil || !strings.Contains(err.Error(), "could not read") {
		t.Fatalf("got %v", err)
	}
	bad := filepath.Join(dir, "bad.json")
	_ = os.WriteFile(bad, []byte(`{"name": ""}`), 0o644)
	if _, err := warehouse.Load(bad); err == nil || !strings.Contains(err.Error(), "bad.json: the warehouse needs a name") {
		t.Fatalf("got %v", err)
	}
}

func TestFillsMayRunOverTheTypicalVolume(t *testing.T) {
	f := parse(t, `{"name": "x", "casks": [{"id": "a", "type": "barrel", "filled": "2019-04-15",
	  "strength": "125 proof", "volume": "53 us gal"}]}`)
	if v := f.Casks[0].Volume; v < 200.6 || v > 200.7 {
		t.Fatalf("53 gallons in a barrel: %v", v)
	}
	_, err := warehouse.Parse(strings.NewReader(`{"name": "x", "casks": [{"id": "a", "type": "barrel",
	  "filled": "2019-04-15", "strength": "125 proof", "volume": "207 l"}]}`))
	if err == nil || !strings.Contains(err.Error(), "does not fit") {
		t.Fatalf("got %v", err)
	}
}
