package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestSchema(t *testing.T) {
	r := run("schema")
	code(t, r, cli.OK)
	var doc map[string]any
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "s.json")
	r = run("schema", "--out", out)
	code(t, r, cli.OK)
	raw, err := os.ReadFile(out)
	if err != nil || len(raw) < 1000 {
		t.Fatalf("got %v %d bytes", err, len(raw))
	}
	if r := run("schema", "x"); r.code != cli.Usage {
		t.Fatal("a file argument")
	}
	if r := run("schema", "--out", filepath.Join(t.TempDir(), "no", "s.json")); r.code != cli.Failed {
		t.Fatal("unwritable")
	}
}
