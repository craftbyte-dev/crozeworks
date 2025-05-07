package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/craftbyte-dev/crozeworks/warehouse"
)

func init() {
	register("history", command{
		summary: "what happened in a warehouse or to one cask: fills, gauges, samples and moves",
		usage:   "crozeworks history [--cask ID] [--from DATE] [--until DATE] [--kind K] [--json] WAREHOUSE.json",
		run:     runHistory,
	})
	examples["history"] = "crozeworks history --from 2019-01-01 --until 2022-12-31 examples/hollow-fork.json"
}

func runHistory(e env, args []string) error {
	fs := flags("history")
	id := fs.String("cask", "", "only this cask")
	fromText := fs.String("from", "", "from this date")
	untilText := fs.String("until", "", "up to this date")
	kind := fs.String("kind", "", "only these kinds, split by commas: filled, gauged, sampled, moved")
	asJSON := fs.Bool("json", false, "write the events as JSON")
	path, err := oneFile(fs, args)
	if err != nil {
		return err
	}
	var from, until time.Time
	for _, d := range []struct {
		text string
		into *time.Time
		name string
	}{{*fromText, &from, "--from"}, {*untilText, &until, "--until"}} {
		if d.text == "" {
			continue
		}
		if *d.into, err = time.Parse(warehouse.DateLayout, d.text); err != nil {
			return usagef("%s: %q is not a date written 2019-01-01", d.name, d.text)
		}
	}
	var kinds []string
	if *kind != "" {
		for _, k := range strings.Split(*kind, ",") {
			k = strings.TrimSpace(strings.ToLower(k))
			if k != "filled" && k != "gauged" && k != "sampled" && k != "moved" {
				return usagef("--kind: %q is not filled, gauged, sampled or moved", k)
			}
			kinds = append(kinds, k)
		}
	}
	f, _, err := loadWarehouse(path, "")
	if err != nil {
		return err
	}
	events := f.History(from, until, kinds...)
	if *id != "" {
		var mine []warehouse.Event
		found := false
		for _, c := range f.Casks {
			found = found || strings.EqualFold(c.ID, *id)
		}
		if !found {
			return fmt.Errorf("no cask %q in %s", *id, f.Name)
		}
		for _, ev := range events {
			if strings.EqualFold(ev.Cask, *id) {
				mine = append(mine, ev)
			}
		}
		events = mine
	}
	if *asJSON {
		rows := make([]map[string]string, len(events))
		for i, ev := range events {
			rows[i] = map[string]string{"date": ev.Date.Format(warehouse.DateLayout), "cask": ev.Cask, "kind": ev.Kind,
				"what": ev.What}
		}
		return writeJSON(e, rows)
	}
	if len(events) == 0 {
		fmt.Fprintln(e.stdout, "nothing happened then")
		return nil
	}
	t := newTable(e.stdout, "date", "cask", "", "")
	for _, ev := range events {
		t.row(ev.Date.Format(warehouse.DateLayout), ev.Cask, ev.Kind, ev.What)
	}
	t.flush()
	return nil
}
