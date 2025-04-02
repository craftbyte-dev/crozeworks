package cli_test

import (
	"os"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

// TestEveryCommandRunsInTheExamplesJob keeps the CI examples job honest: every command
// must be run there at least once.
func TestEveryCommandRunsInTheExamplesJob(t *testing.T) {
	raw, err := os.ReadFile("../../.github/workflows/ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	at := strings.Index(text, "\n  examples:")
	if at < 0 {
		t.Fatal("no examples job")
	}
	job := text[at:]
	names := cli.Commands()
	if len(names) < 15 {
		t.Fatalf("only %d commands", len(names))
	}
	for _, n := range names {
		if !strings.Contains(job, "./crozeworks "+n+" ") && !strings.Contains(job, "./crozeworks "+n+"\n") {
			t.Fatalf("the examples job never runs %q", n)
		}
	}
}

// TestEveryCommandHasAHelpExample keeps help useful.
func TestEveryCommandHasAHelpExample(t *testing.T) {
	for _, n := range cli.Commands() {
		r := run("help", n)
		code(t, r, cli.OK)
		if !strings.Contains(r.out, "example: crozeworks "+n) {
			t.Fatalf("%s has no example:\n%s", n, r.out)
		}
	}
}
