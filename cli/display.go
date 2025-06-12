package cli

// How values are written: in the units asked for, never as -0, in tables lined up by
// column.

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/craftbyte-dev/crozeworks/units"
)

// unitsFlag adds the --units option.
func unitsFlag(fs *flag.FlagSet) *string {
	return fs.String("units", "", "write results in si, us or imperial units")
}

// system reads the --units option, or the given default when it is empty.
func system(override string, fallback units.System) (units.System, error) {
	if override == "" {
		return fallback, nil
	}
	s, err := units.SystemNamed(override)
	if err != nil {
		return units.System{}, usagef("--units: %v", err)
	}
	return s, nil
}

// number writes a plain number to the given decimals, never as -0.
func number(v float64, decimals int) string { return units.Number(v, decimals) }

// round rounds a value for JSON output.
func round(v float64, decimals int) float64 {
	p := math.Pow(10, float64(decimals))
	r := math.Round(v*p) / p
	if r == 0 {
		return 0
	}
	return r
}

// table lines up rows of cells under a header. Lines are trimmed of the padding an empty
// last cell leaves, so output pastes cleanly into a document.
type table struct {
	w   *tabwriter.Writer
	buf bytes.Buffer
	out io.Writer
}

func newTable(out io.Writer, header ...string) *table {
	t := &table{out: out}
	t.w = tabwriter.NewWriter(&t.buf, 0, 0, 2, ' ', 0)
	t.row(header...)
	return t
}

func (t *table) row(cells ...string) {
	fmt.Fprintln(t.w, "  "+strings.Join(cells, "\t"))
}

func (t *table) flush() {
	t.w.Flush()
	for _, line := range strings.SplitAfter(t.buf.String(), "\n") {
		if line == "" {
			continue
		}
		fmt.Fprint(t.out, strings.TrimRight(strings.TrimSuffix(line, "\n"), " ")+"\n")
	}
	t.buf.Reset()
}

// writeJSON writes a document indented, as every --json option does.
func writeJSON(e env, doc any) error {
	enc := json.NewEncoder(e.stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(doc)
}

// writeFile writes a drawing or report a command was asked to save.
func writeFile(path, content string) error {
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return fmt.Errorf("could not write %s: %w", path, err)
	}
	return nil
}

// oakVolume writes a volume of oak, m3: in board feet where lumber is sold so, else litres.
func oakVolume(sys units.System, m3 float64) string {
	if sys.Name == "us" {
		return units.Format(m3*1000, units.Volume, "board feet", 1)
	}
	return units.Format(m3*1000, units.Volume, "litres", 1)
}

// surfaceRatio writes how much oak each unit of spirit touches, in the system's units.
func surfaceRatio(sys units.System, cm2PerLitre float64) string {
	if sys.Name == "si" {
		return number(cm2PerLitre, 1) + " cm2 for each litre"
	}
	perGallon := cm2PerLitre / (units.Inch * units.Inch * 1e4) * units.Litres(sys.Volume)
	return number(perGallon, 1) + " sq in for each " + sys.Volume
}

// long writes a long run of iron or rush in metres, or feet where lengths are written in
// inches.
func long(sys units.System, metres float64) string {
	if sys.Length == "in" {
		return units.Format(metres, units.Length, "ft", 0)
	}
	return units.Format(metres, units.Length, "m", 0)
}
