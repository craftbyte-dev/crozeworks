package cli_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

// metric finds a metric unit written after a number.
var metric = regexp.MustCompile(`\d (l|mm|kg|m|m2|kg/m3|C)\b|cm2|litres of oak`)

// TestUSOutputHasNoMetricUnits runs the commands that write quantities in US units and
// holds every line free of metric units. Litres of pure alcohol stay, as they are the
// measure duty is reckoned in on either side of the Atlantic.
func TestUSOutputHasNoMetricUnits(t *testing.T) {
	cases := [][]string{
		{"gauge", "--cask", "barrel"},
		{"dip", "--cask", "barrel", "--wet", "15in", "--strength", "62.5%"},
		{"dipchart", "--cask", "barrel", "--step", "2in"},
		{"staves", "--cask", "barrel"},
		{"head", "--cask", "barrel"},
		{"hoops", "--cask", "barrel"},
		{"regauge", "--cask", "barrel", "--gross", "500lb", "--strength", "62.5%"},
		{"reduce", "--volume", "53usgal", "--strength", "62.5%", "--to", "45%"},
		{"strength", "125", "proof"},
		{"evaporate", "--cask", "barrel", "--strength", "62.5%", "--years", "2"},
		{"rejuvenate", "--cask", "barrel", "--fill-number", "3", "--seasons", "bourbon"},
		{"oak", "--log", "2ft"},
		{"info", "--on", "2025-03-01", hollowFork},
		{"list", "--on", "2025-03-01", hollowFork},
		{"cask", "C-19-0101", "--on", "2025-03-01", hollowFork},
		{"forecast", "--years", "2", "--on", "2025-03-01", hollowFork},
		{"stock", "--from", "2023-01-01", "--until", "2025-03-01", hollowFork},
	}
	for _, args := range cases {
		r := run(append(args, "--units", "us")...)
		if r.code != cli.OK {
			t.Fatalf("%v: exit %d: %s", args, r.code, r.err)
		}
		for _, line := range strings.Split(r.out, "\n") {
			clean := strings.ReplaceAll(line, "at 20 C", "")
			if metric.MatchString(clean) {
				t.Fatalf("%v writes a metric unit in US output: %q", args, line)
			}
		}
	}
}

func TestOakInBoardFeet(t *testing.T) {
	r := run("staves", "--cask", "barrel", "--units", "us")
	code(t, r, cli.OK)
	contains(t, r, "board feet of oak in the staves")
	r = run("gauge", "--cask", "barrel", "--units", "imperial")
	code(t, r, cli.OK)
	contains(t, r, "sq in for each imp gal")
	r = run("strength", "50%", "--units", "us", "--at", "60F")
	code(t, r, cli.OK)
	contains(t, r, "lb/us gal at 60.0 F")
	if r := run("strength", "50%", "--units", "x"); r.code != cli.Usage || r.out != "" {
		t.Fatalf("a bad --units writes nothing: %d %q", r.code, r.out)
	}
}
