package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestExplain(t *testing.T) {
	r := run("explain", "angels")
	code(t, r, cli.OK)
	contains(t, r, "Van Laar", "rickhouse")
	for _, line := range strings.Split(strings.TrimSpace(r.out), "\n") {
		if len(line) > 88 {
			t.Fatalf("line too long: %q", line)
		}
	}
	r = run("explain")
	code(t, r, cli.OK)
	contains(t, r, "angels\ncontraction\ndip\n")
	r = run("explain", "--list")
	code(t, r, cli.OK)
	r = run("explain", "--width", "40", "solera")
	code(t, r, cli.OK)
	for _, line := range strings.Split(strings.TrimSpace(r.out), "\n") {
		if len(line) > 40 {
			t.Fatalf("line too long: %q", line)
		}
	}
}

func TestExplainMistakes(t *testing.T) {
	for _, args := range [][]string{{"explain", "weather"}, {"explain", "dip", "oak"}, {"explain", "--width", "5", "dip"}} {
		if r := run(args...); r.code != cli.Usage {
			t.Fatalf("%v: got %d %q", args, r.code, r.err)
		}
	}
}
