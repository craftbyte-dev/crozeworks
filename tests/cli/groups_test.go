package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestEveryCommandIsInOneGroup(t *testing.T) {
	seen := map[string]string{}
	for g, cmds := range cli.Groups() {
		for _, c := range cmds {
			if other, ok := seen[c]; ok {
				t.Fatalf("%s is in %s and %s", c, other, g)
			}
			seen[c] = g
		}
	}
	for _, c := range cli.Commands() {
		if _, ok := seen[c]; !ok {
			t.Fatalf("%s is in no group", c)
		}
	}
	if len(seen) != len(cli.Commands()) {
		t.Fatalf("groups name %d commands, there are %d", len(seen), len(cli.Commands()))
	}
}

func TestOverviewIsGrouped(t *testing.T) {
	r := run("help")
	code(t, r, cli.OK)
	contains(t, r, "gauging:\n  catalogue", "cooperage:\n  staves", "the warehouse:\n  info", "files and help:")
	if strings.Contains(r.out, "other:") {
		t.Fatal("every command has a group")
	}
	if strings.Index(r.out, "gauging:") > strings.Index(r.out, "cooperage:") {
		t.Fatal("gauging comes first")
	}
}
