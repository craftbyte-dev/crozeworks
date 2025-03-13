package cli

import (
	"fmt"

	"github.com/craftbyte-dev/crozeworks/duty"
	"github.com/craftbyte-dev/crozeworks/strength"
	"github.com/craftbyte-dev/crozeworks/units"
	"github.com/craftbyte-dev/crozeworks/warehouse"
)

func init() {
	register("duty", command{
		summary: "the excise duty on spirit, or held suspended on every cask in a warehouse",
		usage: "crozeworks duty (--scheme S | --rate R --per lpa|pg [--currency C]) " +
			"(--volume V --strength S | WAREHOUSE.json [--on DATE]) [--already Q] [--json]",
		run: runDuty,
	})
	examples["duty"] = "crozeworks duty --rate 32.79 --per lpa --currency GBP --on 2025-03-01 examples/kilnbrae.json"
}

func runDuty(e env, args []string) error {
	fs := flags("duty")
	override := unitsFlag(fs)
	onText := onFlag(fs)
	schemeName := fs.String("scheme", "", "a duty scheme: us-federal or us-federal-flat")
	rate := fs.Float64("rate", 0, "a flat rate of duty, money per --per")
	perText := fs.String("per", "lpa", "what a flat rate is charged on: lpa or pg")
	currency := fs.String("currency", "", "the currency of a flat rate, for the report")
	volText := fs.String("volume", "", "a volume of spirit to work the duty on")
	strText := fs.String("strength", "", "its strength")
	already := fs.Float64("already", 0, "the quantity released earlier this year, for tiered schemes")
	asJSON := fs.Bool("json", false, "write the result as JSON")
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	var s duty.Scheme
	switch {
	case *schemeName != "" && *rate != 0:
		return usagef("give --scheme or --rate, not both")
	case *schemeName != "":
		if s, err = duty.Named(*schemeName); err != nil {
			return usagef("--scheme: %v", err)
		}
	case *rate != 0:
		basis, err := duty.BasisNamed(*perText)
		if err != nil {
			return usagef("--per: %v", err)
		}
		if s, err = duty.Flat(*rate, basis, *currency); err != nil {
			return usagef("--rate: %v", err)
		}
	default:
		return usagef("give a --scheme or a --rate")
	}
	if *already < 0 {
		return usagef("--already cannot be negative")
	}
	money := func(v float64) string {
		if s.Currency == "" {
			return number(v, 2)
		}
		return number(v, 2) + " " + s.Currency
	}
	if *volText != "" || *strText != "" {
		if len(files) > 0 {
			return usagef("give a --volume and --strength or a warehouse file, not both")
		}
		vol, err := units.Positive(*volText, units.Volume)
		if err != nil {
			return usagef("--volume: %v", err)
		}
		abv, err := strength.Parse(*strText)
		if err != nil {
			return usagef("--strength: %v", err)
		}
		amount := s.Basis.Amount(vol, abv)
		total, parts, err := s.Due(amount, *already)
		if err != nil {
			return err
		}
		if *asJSON {
			return writeJSON(e, map[string]any{"amount": round(amount, 3), "basis": s.Basis.String(),
				"duty": round(total, 2), "currency": s.Currency, "tiers": len(parts)})
		}
		fmt.Fprintf(e.stdout, "%s at %s is %s %s\n", units.Metric.Write(vol, units.Volume), strength.Percent(abv),
			number(amount, 2), s.Basis.Plural())
		for _, p := range parts {
			fmt.Fprintf(e.stdout, "  tier %d: %s at %s\n", p.Tier, number(p.Amount, 2), money(p.Duty))
		}
		fmt.Fprintf(e.stdout, "  duty %s\n", money(total))
		return nil
	}
	if len(files) != 1 {
		return usagef("give a --volume and --strength, or one warehouse file")
	}
	on, err := onDate(*onText)
	if err != nil {
		return err
	}
	f, sys, err := loadWarehouse(files[0], *override)
	if err != nil {
		return err
	}
	type row struct {
		ID       string  `json:"id"`
		Volume   float64 `json:"volume_l"`
		Strength float64 `json:"strength"`
		Amount   float64 `json:"amount"`
		From     string  `json:"from"`
	}
	var rows []row
	sum := 0.0
	for _, c := range f.Casks {
		if c.Filled.After(on) {
			continue
		}
		r := row{ID: c.ID, Volume: c.Volume, Strength: c.Strength, From: "fill"}
		if g, ok := c.Latest(on); ok {
			r.Volume, r.From = g.Volume, "gauge "+g.Date.Format(warehouse.DateLayout)
			if g.Strength > 0 {
				r.Strength = g.Strength
			}
		}
		r.Amount = s.Basis.Amount(r.Volume, r.Strength)
		sum += r.Amount
		rows = append(rows, r)
	}
	total, _, err := s.Due(sum, *already)
	if err != nil {
		return err
	}
	if *asJSON {
		return writeJSON(e, map[string]any{"warehouse": f.Name, "on": on.Format(warehouse.DateLayout),
			"basis": s.Basis.String(), "amount": round(sum, 2), "duty": round(total, 2), "currency": s.Currency,
			"casks": rows})
	}
	fmt.Fprintf(e.stdout, "duty held in %s on %s, from each cask's last gauge or its fill\n", f.Name,
		on.Format("2 January 2006"))
	t := newTable(e.stdout, "cask", "volume", "strength", s.Basis.Plural(), "from")
	for _, r := range rows {
		t.row(r.ID, sys.Write(r.Volume, units.Volume), strength.Percent(r.Strength), number(r.Amount, 2), r.From)
	}
	t.flush()
	fmt.Fprintf(e.stdout, "\n%d casks, %s %s, duty %s if all left bond at once\n", len(rows), number(sum, 1),
		s.Basis.Plural(), money(total))
	return nil
}
