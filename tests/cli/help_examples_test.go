package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

// copyExamples copies the examples folder into a fresh directory, so a help example that
// writes a file writes it there and not into the repository.
func copyExamples(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "examples"), 0o755); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir("../../examples")
	if err != nil {
		t.Fatal(err)
	}
	for _, en := range entries {
		raw, err := os.ReadFile(filepath.Join("../../examples", en.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "examples", en.Name()), raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// TestEveryHelpExampleRuns runs the example help gives for each command as written, and
// holds it to an exit of 0, or 3 for a command that found something.
func TestEveryHelpExampleRuns(t *testing.T) {
	dir := copyExamples(t)
	wd, _ := os.Getwd()
	examples := map[string]string{}
	for _, n := range cli.Commands() {
		r := run("help", n)
		for _, line := range strings.Split(r.out, "\n") {
			if ex, ok := strings.CutPrefix(line, "example: crozeworks "); ok {
				examples[n] = ex
			}
		}
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(wd) }()
	for n, ex := range examples {
		r := run(words(ex)...)
		if r.code != cli.OK && r.code != cli.Findings {
			t.Fatalf("help's example for %s fails with %d: crozeworks %s\n%s", n, r.code, ex, r.err)
		}
		if r.out == "" && !strings.Contains(ex, "--out") {
			t.Fatalf("help's example for %s writes nothing: crozeworks %s", n, ex)
		}
	}
	if len(examples) != len(cli.Commands()) {
		t.Fatalf("%d examples for %d commands", len(examples), len(cli.Commands()))
	}
	if _, err := os.Stat(filepath.Join(dir, "warehouse.schema.json")); err != nil {
		t.Fatal("the schema example writes its file where it is run")
	}
}

func TestHelpAll(t *testing.T) {
	r := run("help", "--all")
	code(t, r, cli.OK)
	contains(t, r, "# gauging\n\ncatalogue: ", "# files and help", "usage: crozeworks solera", "example: crozeworks dip")
	for _, n := range cli.Commands() {
		if !strings.Contains(r.out, "\n"+n+": ") && !strings.HasPrefix(r.out, n+": ") {
			t.Fatalf("help --all lacks %s", n)
		}
	}
	if run("help", "all").out != r.out {
		t.Fatal("help all and help --all differ")
	}
}
