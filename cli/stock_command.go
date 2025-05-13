package cli

import (
	"fmt"
	"time"

	"github.com/craftbyte-dev/crozeworks/stock"
	"github.com/craftbyte-dev/crozeworks/units"
	"github.com/craftbyte-dev/crozeworks/warehouse"
)

func init() {
	register("stock", command{
		summary: "the stock book for a period: opening stock, casks filled, samples drawn, losses, closing stock",
		usage:   "crozeworks stock --from DATE [--until DATE] [--casks] [--json] WAREHOUSE.json",
		run:     runStock,
	})
	examples["stock"] = "crozeworks stock --from 2024-01-01 --until 2024-12-31 examples/kilnbrae.json"
}

func runStock(e env, args []string) error {
	fs := flags("stock")
	override := unitsFlag(fs)
	fromText := fs.String("from", "", "the start of the period")
	untilText := fs.String("until", "", "the end of the period (today)")
	perCask := fs.Bool("casks", false, "a line for every cask")
	asJSON := fs.Bool("json", false, "write the book as JSON")
	path, err := oneFile(fs, args)
	if err != nil {
		return err
	}
	if *fromText == "" {
		return usagef("give the --from date the period starts")
	}
	from, err := time.Parse(warehouse.DateLayout, *fromText)
	if err != nil {
		return usagef("--from: %q is not a date written 2024-01-01", *fromText)
	}
	until, err := onDate(*untilText)
	if err != nil {
		return usagef("--until: %q is not a date written 2024-12-31", *untilText)
	}
	if !until.After(from) {
		return usagef("the period must end after it starts")
	}
	f, sys, err := loadWarehouse(path, *override)
	if err != nil {
		return err
	}
	b, err := stock.Account(f, from, until)
	if err != nil {
		return err
	}
	amount := func(a stock.Amount) map[string]float64 {
		return map[string]float64{"litres": round(a.Litres, 2), "lpa": round(a.Alcohol, 2)}
	}
	if *asJSON {
		doc := map[string]any{"warehouse": f.Name, "from": from.Format(warehouse.DateLayout),
			"until": until.Format(warehouse.DateLayout), "opening": amount(b.Opening), "receipts": amount(b.Receipts),
			"samples": amount(b.Samples), "losses": amount(b.Losses), "closing": amount(b.Closing),
			"loss_rate": round(b.LossRate(), 4)}
		if *perCask {
			lines := make([]map[string]any, len(b.Lines))
			for i, l := range b.Lines {
				lines[i] = map[string]any{"cask": l.Cask, "opening": amount(l.Opening), "receipt": amount(l.Receipt),
					"samples": amount(l.Samples), "loss": amount(l.Loss), "closing": amount(l.Closing)}
			}
			doc["casks"] = lines
		}
		return writeJSON(e, doc)
	}
	fmt.Fprintf(e.stdout, "%s stock book, %s to %s\n", f.Name, from.Format("2 January 2006"), until.Format("2 January 2006"))
	t := newTable(e.stdout, "", "bulk", "pure alcohol")
	for _, r := range []struct {
		name string
		a    stock.Amount
	}{{"opening stock", b.Opening}, {"casks filled", b.Receipts}, {"samples drawn", b.Samples},
		{"lost to the air and leaks", b.Losses}, {"closing stock", b.Closing}} {
		t.row(r.name, sys.Write(r.a.Litres, units.Volume), number(r.a.Alcohol, 2)+" lpa")
	}
	t.flush()
	fmt.Fprintf(e.stdout, "\nlosses run at %s%% of the alcohol held a year\n", number(b.LossRate()*100, 2))
	if *perCask {
		fmt.Fprintln(e.stdout)
		t = newTable(e.stdout, "cask", "opening", "filled", "samples", "lost", "closing")
		for _, l := range b.Lines {
			t.row(l.Cask, number(l.Opening.Alcohol, 2), number(l.Receipt.Alcohol, 2), number(l.Samples.Alcohol, 3),
				number(l.Loss.Alcohol, 2), number(l.Closing.Alcohol, 2))
		}
		t.flush()
		fmt.Fprintln(e.stdout, "in litres of pure alcohol")
	}
	return nil
}
