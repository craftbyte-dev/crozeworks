package cli

import (
	"fmt"
	"strings"

	"github.com/craftbyte-dev/crozeworks/bill"
	"github.com/craftbyte-dev/crozeworks/cask"
	"github.com/craftbyte-dev/crozeworks/units"
	"github.com/craftbyte-dev/crozeworks/wood"
)

func init() {
	register("bill", command{
		summary: "what it takes to make a run of casks: staves, heading, hoop iron, rivets, rush, logs and hours",
		usage: "crozeworks bill --cask NAME --count N [--staves N] [--boards N] [--spoilage S] [--method sawn|rived] " +
			"[--log D] [--json]",
		run: runBill,
	})
	examples["bill"] = "crozeworks bill --cask hogshead --count 120 --method sawn"
}

func runBill(e env, args []string) error {
	fs := flags("bill")
	override := unitsFlag(fs)
	name := fs.String("cask", "", "the standard size to make")
	count := fs.Int("count", 1, "how many casks")
	staves := fs.Int("staves", 0, "staves a cask (the even ring's usual)")
	boards := fs.Int("boards", 4, "boards in each head")
	spoilText := fs.String("spoilage", "5%", "the share of staves split or spoilt in raising")
	method := fs.String("method", "", "sawn or rived (as the cask's oak is usually worked)")
	logText := fs.String("log", "600 mm", "the diameter of the logs the staves come from")
	asJSON := fs.Bool("json", false, "write the bill as JSON")
	if err := noFiles(fs, args); err != nil {
		return err
	}
	sys, err := system(*override, units.Metric)
	if err != nil {
		return err
	}
	if *name == "" {
		return usagef("name the standard --cask to make")
	}
	entry, err := cask.Named(*name)
	if err != nil {
		return usagef("--cask: %v", err)
	}
	spoil, err := fraction(*spoilText)
	if err != nil {
		return usagef("--spoilage: %v", err)
	}
	species, _ := wood.Named(entry.Wood)
	how := wood.Rived
	if species.Sawn {
		how = wood.Sawn
	}
	switch strings.ToLower(*method) {
	case "":
	case "sawn":
		how = wood.Sawn
	case "rived", "split":
		how = wood.Rived
	default:
		return usagef("--method: sawn or rived, not %q", *method)
	}
	logD, err := units.Positive(*logText, units.Length)
	if err != nil {
		return usagef("--log: %v", err)
	}
	b, err := bill.Draw(bill.Spec{Entry: entry, Count: *count, Staves: *staves, Boards: *boards, Ends: 0.03,
		Iron: 0.038, IronT: 0.0018, Method: how, Spoilage: spoil,
		Log: wood.Log{Diameter: logD, Length: 4, Sapwood: 0.03, Core: 0.04}})
	if err != nil {
		return err
	}
	if *asJSON {
		return writeJSON(e, map[string]any{"casks": b.Casks, "staves": b.Staves, "head_boards": b.HeadBoards,
			"stave_length_mm": round(b.StaveLength*1000, 0), "oak_m3": round(b.Oak, 3), "iron_m": round(b.IronLength, 1),
			"iron_kg": round(b.IronMass, 1), "rivets": b.Rivets, "rush_m": round(b.Rush, 1), "logs": round(b.Logs, 1),
			"hours": round(b.Hours, 1), "method": how.String()})
	}
	fmt.Fprintf(e.stdout, "%d %ss of %s oak, %s:\n", b.Casks, entry.Name, entry.Wood, how)
	t := newTable(e.stdout, "material", "for them all")
	t.row("stave blanks", fmt.Sprintf("%d, %s long", b.Staves, sys.Write(b.StaveLength, units.Length)))
	t.row("heading boards", fmt.Sprint(b.HeadBoards))
	t.row("oak in the casks", oakVolume(sys, b.Oak))
	t.row("logs to cut it from", number(b.Logs, 1)+" of "+sys.Write(logD, units.Length)+" by 4 m")
	t.row("hoop iron", long(sys, b.IronLength)+", "+sys.Show(b.IronMass, units.Mass, 1))
	t.row("rivets", fmt.Sprint(b.Rivets))
	t.row("rush for the heads", long(sys, b.Rush))
	t.row("cooper's hours", number(b.Hours, 0))
	t.flush()
	return nil
}
