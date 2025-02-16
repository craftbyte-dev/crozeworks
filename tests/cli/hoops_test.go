package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestHoops(t *testing.T) {
	r := run("hoops", "--cask", "barrel")
	code(t, r, cli.OK)
	contains(t, r, "barrel: six hoops of 1.8 mm iron", "head", "quarter", "bilge", "make to",
		"truss in this order:", "1. head hoop at the first end", "5. head hoop at the second end")
	if strings.Contains(r.out, "drive again") {
		t.Fatal("no drying asked for")
	}
}

func TestHoopsOnADryCask(t *testing.T) {
	r := run("hoops", "--cask", "barrel", "--dry", "0.8")
	code(t, r, cli.OK)
	contains(t, r, "drive again")
	r = run("hoops", "--cask", "barrel", "--dry", "6")
	if r.code != cli.Failed || !strings.Contains(r.err, "the bilge hoops") {
		t.Fatalf("got %d %q", r.code, r.err)
	}
}

func TestHoopsJSON(t *testing.T) {
	r := run("hoops", "--cask", "hogshead", "--dry", "0.5", "--json")
	code(t, r, cli.OK)
	var doc struct {
		Hoops []map[string]any `json:"hoops"`
		Kg    float64          `json:"iron_kg"`
	}
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Hoops) != 3 || doc.Kg < 4 || doc.Kg > 9 {
		t.Fatalf("got %+v", doc)
	}
	for _, h := range doc.Hoops {
		if h["make_to_mm"].(float64) >= h["seated_mm"].(float64) {
			t.Fatalf("a hoop is made smaller than where it seats: %v", h)
		}
		if _, ok := h["redrive_mm"]; !ok {
			t.Fatal("redrive missing")
		}
	}
}

func TestHoopsMistakes(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"hoops", "--cask", "barrel", "--width", "x"}, "--width"},
		{[]string{"hoops", "--cask", "barrel", "--ends", "-3mm"}, "--ends"},
		{[]string{"hoops", "--cask", "barrel", "--units", "x"}, "--units"},
		{[]string{"hoops", "--cask", "barrel", "--stave", "-1mm"}, "--stave"},
		{[]string{"hoops"}, "name a standard"},
		{[]string{"hoops", "--cask", "barrel", "y"}, "takes no file"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != cli.Usage || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
	for _, args := range [][]string{
		{"hoops", "--cask", "barrel", "--drive", "200mm"},
		{"hoops", "--cask", "barrel", "--width", "0mm"},
	} {
		if r := run(args...); r.code != cli.Failed {
			t.Fatalf("%v: got %d %q", args, r.code, r.err)
		}
	}
}
