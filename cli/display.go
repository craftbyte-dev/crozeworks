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
