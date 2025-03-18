package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestReduce(t *testing.T) {
	r := run("reduce", "--volume", "639l", "--strength", "60.7%", "--to", "46%", "--bottle", "70cl")
	code(t, r, cli.OK)
	contains(t, r, "639.0 l at 60.7% brought to 46.0%", "add", "of water to make 843.2 l", "the shrink of mixing",
		"fills 1204 bottles of 0.70 l", "in 3 stages", "stage", "makes")
}

func TestReduceOneStageWithDuty(t *testing.T) {
	r := run("reduce", "--volume", "100l", "--strength", "48%", "--to", "46%", "--rate", "32.79", "--currency", "GBP")
	code(t, r, cli.OK)
	contains(t, r, "duty 10.56 GBP a bottle")
	if strings.Contains(r.out, "stages") {
		t.Fatal("one stage needs no table")
	}
}

func TestReduceUS(t *testing.T) {
	r := run("reduce", "--volume", "53 us gal", "--strength", "125 proof", "--to", "90 proof", "--bottle", "750 ml",
		"--units", "us", "--json")
	code(t, r, cli.OK)
	var doc map[string]float64
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["bottles"] < 370 || doc["bottles"] > 375 || doc["stages"] != 4 {
		t.Fatalf("got %v", doc)
	}
	r = run("reduce", "--volume", "10l", "--strength", "60%", "--to", "40%", "--rate", "2", "--json")
	code(t, r, cli.OK)
	if !strings.Contains(r.out, "duty_per_bottle") {
		t.Fatal("duty missing")
	}
}

func TestReduceMistakes(t *testing.T) {
	base := []string{"reduce", "--volume", "10l", "--strength", "60%", "--to", "40%"}
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"reduce", "--strength", "60%", "--to", "40%"}, "--volume"},
		{[]string{"reduce", "--volume", "10l", "--to", "40%"}, "--strength"},
		{[]string{"reduce", "--volume", "10l", "--strength", "60%"}, "--to"},
		{append(base, "--bottle", "0 l"), "--bottle"},
		{append(base, "--stage", "0"), "--stage"},
		{append(base, "--rate", "2", "--per", "cup"), "--per"},
		{append(base, "--rate", "-2"), "--rate"},
		{append(base, "--units", "x"), "--units"},
		{append(base, "file.json"), "takes no file"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != cli.Usage || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
	r := run("reduce", "--volume", "10l", "--strength", "40%", "--to", "60%")
	if r.code != cli.Failed || !strings.Contains(r.err, "cannot take") {
		t.Fatalf("got %d %q", r.code, r.err)
	}
}
