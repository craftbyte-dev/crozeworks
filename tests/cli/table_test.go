package cli_test

import (
	"encoding/csv"
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestTable(t *testing.T) {
	r := run("table", "--from", "55%", "--to", "70%", "--step", "2.5", "--temps", "5,10,15,20,25 C")
	code(t, r, cli.OK)
	contains(t, r, "reading  5.0 C  10.0 C  15.0 C  20.0 C  25.0 C", "55.0%", "70.0%", "true strength at 20 C")
	for _, line := range strings.Split(r.out, "\n")[1:8] {
		f := strings.Fields(line)
		// at 20 C the reading is the true strength
		if f[0][:len(f[0])-1] != f[4] {
			t.Fatalf("the 20 C column must equal the reading: %q", line)
		}
	}
}

func TestTableFahrenheit(t *testing.T) {
	r := run("table", "--temps", "50,68,86 F")
	code(t, r, cli.OK)
	contains(t, r, "10.0 C  20.0 C  30.0 C")
}

func TestTableCSVAndJSON(t *testing.T) {
	r := run("table", "--csv", "--from", "60%", "--to", "62%", "--step", "1")
	code(t, r, cli.OK)
	rows, err := csv.NewReader(strings.NewReader(r.out)).ReadAll()
	if err != nil || len(rows) != 4 || rows[1][0] != "60.00" {
		t.Fatalf("got %v %v", rows, err)
	}
	r = run("table", "--json", "--from", "60%", "--to", "60%", "--temps", "20 C")
	code(t, r, cli.OK)
	var doc []map[string]any
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc) != 1 || doc[0]["true_by_c"].(map[string]any)["20.0"].(float64) != 0.6 {
		t.Fatalf("got %v", doc)
	}
}

func TestTableMistakes(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"table", "--from", "x"}, "--from"},
		{[]string{"table", "--to", "x"}, "--to"},
		{[]string{"table", "--step", "0"}, "--step"},
		{[]string{"table", "--from", "70%", "--to", "40%"}, "--step"},
		{[]string{"table", "--temps", "5,x C"}, "--temps"},
		{[]string{"table", "--temps", "5,60 C"}, "--temps"},
		{[]string{"table", "--csv", "--json"}, "not both"},
		{[]string{"table", "f"}, "takes no file"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != cli.Usage || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
	if r := run("table", "--from", "1%", "--to", "2%", "--temps", "39 C"); r.code != cli.Failed {
		t.Fatalf("off the tables: %d %q", r.code, r.err)
	}
}
