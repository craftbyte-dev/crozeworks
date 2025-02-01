package cli_test

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestDipchartByDepth(t *testing.T) {
	r := run("dipchart", "--cask", "barrel", "--step", "20mm")
	code(t, r, cli.OK)
	contains(t, r, "dip chart for barrel on its side, 199.6 l in all", "0.0 mm", "580.0 mm", "100.0%")
	if n := strings.Count(r.out, "\n"); n != 32 {
		t.Fatalf("got %d lines", n)
	}
}

func TestDipchartDefaultsToTheUnits(t *testing.T) {
	r := run("dipchart", "--cask", "firkin", "--units", "imperial")
	code(t, r, cli.OK)
	contains(t, r, "0.000 in", "0.500 in", "imp gal")
}

func TestDipchartByVolume(t *testing.T) {
	r := run("dipchart", "--cask", "barrel", "--position", "head", "--every", "10 l")
	code(t, r, cli.OK)
	contains(t, r, "on its head", "10.0 l", "190.0 l", "199.6 l")
}

func TestDipchartCSV(t *testing.T) {
	r := run("dipchart", "--cask", "barrel", "--step", "1in", "--csv", "--units", "us")
	code(t, r, cli.OK)
	rows, err := csv.NewReader(strings.NewReader(r.out)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if rows[0][0] != "wet_in" || rows[0][1] != "contents_us gal" {
		t.Fatalf("header %v", rows[0])
	}
	last, _ := strconv.ParseFloat(rows[len(rows)-1][1], 64)
	if last < 52.6 || last > 52.8 {
		t.Fatalf("last row %v", rows[len(rows)-1])
	}
}

func TestDipchartJSON(t *testing.T) {
	r := run("dipchart", "--cask", "quarter", "--step", "50mm", "--json")
	code(t, r, cli.OK)
	var doc struct {
		Cask  string `json:"cask"`
		Lines []struct {
			Wet      float64 `json:"wet_mm"`
			Contents float64 `json:"contents_l"`
		} `json:"lines"`
	}
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Cask != "quarter" || doc.Lines[1].Wet != 50 || doc.Lines[len(doc.Lines)-1].Wet != 519 {
		t.Fatalf("got %+v", doc)
	}
}

func TestDipchartMistakes(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"dipchart", "--cask", "barrel", "--step", "1in", "--every", "1l"}, "not both"},
		{[]string{"dipchart", "--cask", "barrel", "--csv", "--json"}, "not both"},
		{[]string{"dipchart", "--cask", "barrel", "--step", "-1in"}, "--step"},
		{[]string{"dipchart", "--cask", "barrel", "--every", "0 l"}, "--every"},
		{[]string{"dipchart", "--cask", "barrel", "--position", "x"}, "--position"},
		{[]string{"dipchart", "--cask", "barrel", "--units", "x"}, "--units"},
		{[]string{"dipchart"}, "name a standard"},
		{[]string{"dipchart", "--cask", "barrel", "a.csv"}, "takes no file"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != cli.Usage || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
	for _, args := range [][]string{
		{"dipchart", "--cask", "barrel", "--step", "0.1mm"},
		{"dipchart", "--cask", "barrel", "--every", "0.01 l"},
	} {
		if r := run(args...); r.code != cli.Failed {
			t.Fatalf("%v: got %d %q", args, r.code, r.err)
		}
	}
}

func TestDipchartSVG(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "chart.svg")
	r := run("dipchart", "--cask", "hogshead", "--svg", path, "--units", "imperial")
	code(t, r, cli.OK)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<svg", "dip chart: hogshead on its side", "wet dip, in", "contents, imp gal"} {
		if !strings.Contains(string(raw), want) {
			t.Fatalf("drawing lacks %q", want)
		}
	}
	r = run("dipchart", "--cask", "hogshead", "--svg", filepath.Join(dir, "no", "such", "x.svg"))
	if r.code != cli.Failed || !strings.Contains(r.err, "could not write") {
		t.Fatalf("got %d %q", r.code, r.err)
	}
}
