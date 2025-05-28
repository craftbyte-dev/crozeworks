package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestFinish(t *testing.T) {
	r := run("finish", "--cask", "hogshead", "--fill-number", "2", "--seasons", "bourbon", "--years", "10",
		"--into", "octave", "--months", "12")
	code(t, r, cli.OK)
	contains(t, r, "10 years in a hogshead of american white oak, then 1 year in an octave that held sherry",
		"first cask", "finish", "together", "the finish gives")
}

func TestFinishInANewBarrique(t *testing.T) {
	r := run("finish", "--cask", "barrel", "--years", "4", "--into", "barrique", "--into-fill", "1", "--months", "6")
	code(t, r, cli.OK)
	contains(t, r, "barrique that held none")
}

func TestFinishJSON(t *testing.T) {
	r := run("finish", "--json", "--cask", "hogshead", "--fill-number", "3", "--seasons", "bourbon", "--into", "pipe")
	code(t, r, cli.OK)
	var doc map[string]any
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	fin := doc["finish"].(map[string]any)
	if fin["contents"].(float64) <= 0 || doc["finish_share_of_colour"].(float64) <= 0 {
		t.Fatalf("got %v", doc)
	}
}

func TestFinishMistakes(t *testing.T) {
	base := []string{"finish", "--cask", "hogshead", "--fill-number", "2", "--seasons", "bourbon"}
	cases := []struct {
		args []string
		want string
	}{
		{base, "give the finishing cask"},
		{append(base, "--into", "tun"), "--into"},
		{append(base, "--into", "octave", "--months", "0"), "--months"},
		{append(base, "--into", "octave", "--years", "90"), "--years"},
		{append(base, "--into", "octave", "--into-fill", "0"), "--into-fill"},
		{append(base, "--into", "octave", "--into-seasons", "beer"), "--into-seasons"},
		{append(base, "--into", "octave", "--strength", "x"), "--strength"},
		{[]string{"finish", "--cask", "hogshead", "--climate", "x"}, "--climate"},
		{[]string{"finish", "--into", "octave"}, "name a standard"},
		{append(base, "x"), "takes no file"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != cli.Usage || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
	if r := run(append(base, "--into", "octave", "--strength", "95%")...); r.code != cli.Failed {
		t.Fatalf("got %d %q", r.code, r.err)
	}
}
