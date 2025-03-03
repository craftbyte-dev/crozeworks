package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestMatureBourbonBarrel(t *testing.T) {
	r := run("mature", "--cask", "barrel", "--strength", "62.5%", "--climate", "kentucky", "--store", "rickhouse",
		"--floor", "4", "--years", "6")
	code(t, r, cli.OK)
	contains(t, r, "barrel of american white oak, char 3, new", "central Kentucky", "vanilla", "coconut",
		"nine tenths gone by", "indices are against")
	if strings.Count(r.out, "years ") < 4 {
		t.Fatalf("a line a year:\n%s", r.out)
	}
}

func TestMatureSherryButtDefaultsToItsOak(t *testing.T) {
	r := run("mature", "--cask", "butt", "--strength", "63.5%", "--fill-number", "2", "--seasons", "sherry",
		"--years", "3")
	code(t, r, cli.OK)
	contains(t, r, "butt of spanish european oak, medium toast, fill 2, last held sherry")
}

func TestMatureOverOaking(t *testing.T) {
	r := run("mature", "--cask", "quarter", "--oak", "european", "--finish", "light", "--strength", "50%",
		"--climate", "taiwan", "--store", "racked", "--years", "8")
	code(t, r, cli.OK)
	contains(t, r, "watch it for over oaking")
}

func TestMatureJSON(t *testing.T) {
	r := run("mature", "--cask", "hogshead", "--strength", "63.5%", "--fill-number", "2", "--seasons", "bourbon",
		"--years", "12", "--json")
	code(t, r, cli.OK)
	var doc struct {
		Oak   string               `json:"oak"`
		Years []map[string]float64 `json:"years"`
	}
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Oak != "american white" || len(doc.Years) != 13 {
		t.Fatalf("got %+v", doc)
	}
	y := doc.Years[12]
	if y["contents"] <= 0 || y["colour"] <= doc.Years[6]["colour"] || y["volume_l"] >= doc.Years[0]["volume_l"] {
		t.Fatalf("year twelve %v", y)
	}
}

func TestMatureMistakes(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"mature", "--cask", "barrel"}, "give the --strength"},
		{[]string{"mature", "--cask", "barrel", "--strength", "x"}, "--strength"},
		{[]string{"mature", "--cask", "barrel", "--strength", "60%", "--oak", "teak"}, "--oak"},
		{[]string{"mature", "--cask", "barrel", "--strength", "60%", "--finish", "burnt"}, "--finish"},
		{[]string{"mature", "--cask", "barrel", "--strength", "60%", "--fill-number", "0"}, "--fill-number"},
		{[]string{"mature", "--cask", "barrel", "--strength", "60%", "--seasons", "sherry"}, "a first fill"},
		{[]string{"mature", "--cask", "barrel", "--strength", "60%", "--years", "70"}, "--years"},
		{[]string{"mature", "--cask", "barrel", "--strength", "60%", "--climate", "x"}, "--climate"},
		{[]string{"mature", "--cask", "barrel", "--strength", "60%", "--units", "x"}, "--units"},
		{[]string{"mature", "--cask", "barrel", "--strength", "60%", "--stave", "x"}, "--stave"},
		{[]string{"mature", "--strength", "60%"}, "name a standard"},
		{[]string{"mature", "--cask", "barrel", "--strength", "60%", "x"}, "takes no file"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != cli.Usage || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
	for _, args := range [][]string{
		{"mature", "--cask", "barrel", "--strength", "60%", "--fill-number", "2", "--seasons", "beer"},
		{"mature", "--cask", "barrel", "--strength", "95%"},
		{"mature", "--cask", "barrel", "--strength", "60%", "--oak", "red"},
	} {
		if r := run(args...); r.code != cli.Failed {
			t.Fatalf("%v: got %d %q", args, r.code, r.err)
		}
	}
}

func TestMatureAndEvaporateDraw(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "m.svg")
	r := run("mature", "--cask", "barrel", "--strength", "62.5%", "--years", "4", "--svg", path)
	code(t, r, cli.OK)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"barrel of american white oak, char 3", "vanilla", "strength, %", "volume, l"} {
		if !strings.Contains(string(raw), want) {
			t.Fatalf("lacks %q", want)
		}
	}
	if strings.Contains(string(raw), ">contents<") {
		t.Fatal("a first fill has no contents line")
	}
	r = run("evaporate", "--cask", "barrel", "--strength", "62.5%", "--years", "4", "--svg", path, "--units", "us")
	code(t, r, cli.OK)
	raw, _ = os.ReadFile(path)
	if !strings.Contains(string(raw), "volume, us gal") {
		t.Fatal("evaporate drawing")
	}
	for _, cmd := range []string{"mature", "evaporate"} {
		r = run(cmd, "--cask", "barrel", "--strength", "62.5%", "--years", "1", "--svg", filepath.Join(dir, "no", "x.svg"))
		if r.code != cli.Failed {
			t.Fatalf("%s: got %d %q", cmd, r.code, r.err)
		}
	}
}
