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
	contains(t, r, "angels\ncapacity\ncontraction\ndesign\ndip\n")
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

func TestHelpPointsAtARealTopic(t *testing.T) {
	topics := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(run("explain", "--list").out), "\n") {
		topics[line] = true
	}
	commands := map[string]bool{}
	for _, c := range cli.Commands() {
		commands[c] = true
	}
	for cmd, topic := range cli.SeeAlso() {
		if !commands[cmd] {
			t.Fatalf("%s is not a command", cmd)
		}
		if !topics[topic] {
			t.Fatalf("%s points at %s, which is not a topic", cmd, topic)
		}
		r := run("help", cmd)
		contains(t, r, "see: crozeworks explain "+topic)
	}
	for _, topic := range []string{"rotation", "finishing", "stock", "labels", "yield", "design", "logger", "capacity",
		"sampling"} {
		if !topics[topic] {
			t.Fatalf("no topic %s", topic)
		}
	}
}
