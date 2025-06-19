package cli_test

import (
	"os"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

// words splits a command line as a shell would, keeping quoted words whole.
func words(line string) []string {
	var out []string
	var cur strings.Builder
	quote := rune(0)
	inWord := false
	for _, r := range line {
		switch {
		case quote != 0 && r == quote:
			quote = 0
		case quote == 0 && (r == '"' || r == '\''):
			quote, inWord = r, true
		case quote == 0 && r == ' ':
			if inWord {
				out = append(out, cur.String())
				cur.Reset()
				inWord = false
			}
		default:
			cur.WriteRune(r)
			inWord = true
		}
	}
	if inWord {
		out = append(out, cur.String())
	}
	return out
}

func TestWords(t *testing.T) {
	got := words(`staves --widths "62, 71 mm" --cask 'sherry butt' x`)
	want := []string{"staves", "--widths", "62, 71 mm", "--cask", "sherry butt", "x"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("got %q", got)
	}
}

// TestReadmeSamples runs every sample in the README and holds its output to what the
// README shows, byte for byte.
func TestReadmeSamples(t *testing.T) {
	raw, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	wd, _ := os.Getwd()
	if err := os.Chdir("../.."); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(wd) }()
	// a checkout on Windows may carry carriage returns; the commands write none
	blocks := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "```")
	samples := 0
	for i := 1; i < len(blocks); i += 2 {
		block := strings.TrimPrefix(blocks[i], "\n")
		if !strings.HasPrefix(block, "$ crozeworks ") {
			continue
		}
		first, want, _ := strings.Cut(block, "\n")
		args := words(strings.TrimPrefix(first, "$ crozeworks "))
		r := run(args...)
		if r.code != cli.OK && r.code != cli.Findings {
			t.Fatalf("%s: exit %d: %s", first, r.code, r.err)
		}
		if r.out != want {
			t.Fatalf("%s\nREADME shows:\n%s\nbut the command writes:\n%s", first, want, r.out)
		}
		samples++
	}
	if samples < 5 {
		t.Fatalf("only %d samples ran", samples)
	}
}
