package cli

import (
	"fmt"

	"github.com/craftbyte-dev/crozeworks/warehouse"
)

func init() {
	register("compare", command{
		summary: "what changed between two copies of a warehouse file: casks in and out, moves, gauges, samples",
		usage:   "crozeworks compare [--check] [--json] BEFORE.json AFTER.json",
		run:     runCompare,
	})
	examples["compare"] = "crozeworks compare examples/kilnbrae-2023.json examples/kilnbrae.json"
}

func runCompare(e env, args []string) error {
	fs := flags("compare")
	check := fs.Bool("check", false, "exit 3 when anything changed, for scripts")
	asJSON := fs.Bool("json", false, "write the changes as JSON")
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if len(files) != 2 {
		return usagef("give the file before and the file after, not %d files", len(files))
	}
	before, err := warehouse.Load(files[0])
	if err != nil {
		return err
	}
	after, err := warehouse.Load(files[1])
	if err != nil {
		return err
	}
	changes := warehouse.Diff(before, after)
	if *asJSON {
		rows := make([]map[string]string, len(changes))
		for i, c := range changes {
			rows[i] = map[string]string{"cask": c.Cask, "kind": c.Kind, "what": c.What}
		}
		if err := writeJSON(e, rows); err != nil {
			return err
		}
	} else if len(changes) == 0 {
		fmt.Fprintln(e.stdout, "no changes")
	} else {
		counts := map[string]int{}
		t := newTable(e.stdout, "cask", "", "")
		for _, c := range changes {
			t.row(c.Cask, c.Kind, c.What)
			counts[c.Kind]++
		}
		t.flush()
		fmt.Fprintf(e.stdout, "\n%d casks in, %d out, %d moved, %d gauged, %d sampled, %d corrected\n", counts["added"],
			counts["removed"], counts["moved"], counts["gauged"], counts["sampled"], counts["changed"])
	}
	if *check && len(changes) > 0 {
		return errFindings
	}
	return nil
}
