package cli

import (
	"fmt"
	"sort"
	"strings"
)

// groups sorts the commands for the overview by the trade they serve.
var groups = []struct {
	name     string
	commands []string
}{
	{"gauging", []string{"catalogue", "gauge", "dip", "dipchart", "regauge", "strength", "table"}},
	{"cooperage", []string{"design", "staves", "head", "hoops", "oak", "bill", "rejuvenate"}},
	{"maturing", []string{"climate", "evaporate", "sensitivity", "mature", "finish", "solera"}},
	{"vatting and bottling", []string{"pick", "blend", "reduce", "bottle", "label", "duty"}},
	{"the warehouse", []string{"info", "list", "cask", "history", "leaks", "lint", "map", "rotate", "sample",
		"capacity", "forecast", "stock", "compare", "report"}},
	{"files and help", []string{"new", "schema", "explain", "completion"}},
}

// Groups lists the overview's groups and their commands, so tests can hold every command
// to a group.
func Groups() map[string][]string {
	out := map[string][]string{}
	for _, g := range groups {
		out[g.name] = append([]string(nil), g.commands...)
	}
	return out
}

// groupedOverview writes the commands group by group, with any command no group names at
// the end so a new one is never hidden.
func groupedOverview(b *strings.Builder) {
	placed := map[string]bool{}
	for _, g := range groups {
		fmt.Fprintf(b, "%s:\n", g.name)
		for _, n := range g.commands {
			if c, ok := commands[n]; ok {
				fmt.Fprintf(b, "  %-12s %s\n", n, c.summary)
				placed[n] = true
			}
		}
		b.WriteString("\n")
	}
	var rest []string
	for n := range commands {
		if !placed[n] {
			rest = append(rest, n)
		}
	}
	sort.Strings(rest)
	if len(rest) > 0 {
		b.WriteString("other:\n")
		for _, n := range rest {
			fmt.Fprintf(b, "  %-12s %s\n", n, commands[n].summary)
		}
		b.WriteString("\n")
	}
}

// seeAlso is the explain topic behind each command's figures.
var seeAlso = map[string]string{
	"gauge": "gauging", "catalogue": "gauging", "design": "design", "dip": "dip", "dipchart": "dip",
	"strength": "strength", "table": "strength", "regauge": "dip", "staves": "staves", "head": "staves",
	"hoops": "hoops", "oak": "yield", "bill": "yield", "evaporate": "angels", "climate": "logger",
	"sensitivity": "angels", "mature": "oak", "rejuvenate": "oak", "finish": "finishing", "solera": "solera",
	"blend": "contraction", "reduce": "contraction", "pick": "contraction", "duty": "duty", "label": "labels",
	"leaks": "leaks", "rotate": "rotation", "stock": "stock", "forecast": "angels",
	"capacity": "capacity", "sample": "sampling",
}

// SeeAlso is the explain topic behind each command, so tests can hold every one to a real
// topic.
func SeeAlso() map[string]string {
	out := map[string]string{}
	for k, v := range seeAlso {
		out[k] = v
	}
	return out
}
