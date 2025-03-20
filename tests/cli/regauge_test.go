package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestRegauge(t *testing.T) {
	r := run("regauge", "--gross", "286kg", "--tare", "62kg", "--strength", "61.9%")
	code(t, r, cli.OK)
	contains(t, r, "286.0 kg gross less 62.0 kg tare is 224.0 kg of spirit at 61.9%", "at 20 C", "litres of pure alcohol")
}

func TestRegaugeWithACaskAndDip(t *testing.T) {
	r := run("regauge", "--cask", "hogshead", "--gross", "286kg", "--apparent", "61.2%", "--temperature", "11C",
		"--wet", "560mm")
	code(t, r, cli.OK)
	contains(t, r, "62.0 kg tare", "the dip gives")
	r = run("regauge", "--cask", "barrel", "--gross", "230kg", "--strength", "62.5%", "--wet", "500mm")
	code(t, r, cli.OK)
	contains(t, r, "soaked into the oak")
	r = run("regauge", "--cask", "barrel", "--gross", "180kg", "--strength", "62.5%", "--wet", "570mm")
	code(t, r, cli.OK)
	contains(t, r, "dented stave")
}

func TestRegaugeJSON(t *testing.T) {
	r := run("regauge", "--cask", "barrel", "--gross", "200 kg", "--strength", "60%", "--wet", "400mm", "--json")
	code(t, r, cli.OK)
	var doc map[string]float64
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["net_kg"] != 148 || doc["dipped_l"] == 0 {
		t.Fatalf("got %v", doc)
	}
	r = run("regauge", "--tare", "50kg", "--gross", "200 kg", "--strength", "60%", "--json", "--units", "us")
	code(t, r, cli.OK)
	if strings.Contains(r.out, "dipped") {
		t.Fatal("no dip given")
	}
}

func TestRegaugeMistakes(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"regauge", "--tare", "50kg", "--strength", "60%"}, "--gross"},
		{[]string{"regauge", "--gross", "200kg", "--strength", "60%"}, "give the --tare"},
		{[]string{"regauge", "--gross", "200kg", "--cask", "tun", "--strength", "60%"}, "--cask"},
		{[]string{"regauge", "--gross", "200kg", "--tare", "x", "--strength", "60%"}, "--tare"},
		{[]string{"regauge", "--gross", "200kg", "--tare", "50kg"}, "give the --strength"},
		{[]string{"regauge", "--gross", "200kg", "--tare", "50kg", "--strength", "60%", "--wet", "1in"}, "needs the --cask"},
		{[]string{"regauge", "--gross", "200kg", "--cask", "barrel", "--strength", "60%", "--wet", "x"}, "--wet"},
		{[]string{"regauge", "--gross", "200kg", "--tare", "50kg", "--strength", "x"}, "--strength"},
		{[]string{"regauge", "--gross", "200kg", "--tare", "50kg", "--strength", "60%", "--units", "x"}, "--units"},
		{[]string{"regauge", "--gross", "200kg", "--tare", "50kg", "--strength", "60%", "f"}, "takes no file"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != cli.Usage || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
	for _, args := range [][]string{
		{"regauge", "--gross", "40kg", "--tare", "50kg", "--strength", "60%"},
		{"regauge", "--gross", "200kg", "--cask", "barrel", "--strength", "60%", "--wet", "2m"},
	} {
		if r := run(args...); r.code != cli.Failed {
			t.Fatalf("%v: got %d %q", args, r.code, r.err)
		}
	}
}
