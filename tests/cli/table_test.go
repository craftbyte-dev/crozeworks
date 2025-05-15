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

func TestTableOfDensity(t *testing.T) {
	r := run("table", "--of", "density", "--from", "40%", "--to", "50%", "--step", "10", "--temps", "10,20 C")
	code(t, r, cli.OK)
	contains(t, r, "strength  10.0 C  20.0 C", "40.0%", "density, kg/m3")
	lines := strings.Split(r.out, "\n")
	f := strings.Fields(lines[1])
	if f[1] <= f[2] {
		t.Fatalf("spirit is denser cold: %q", lines[1])
	}
}

func TestTableOfWater(t *testing.T) {
	r := run("table", "--of", "water", "--from", "40%", "--to", "60%", "--step", "10", "--down-to", "40%, 46%")
	code(t, r, cli.OK)
	contains(t, r, "strength  to 40.0%  to 46.0%", "litres of water to add to 100 litres")
	lines := strings.Split(r.out, "\n")
	if f := strings.Fields(lines[1]); len(f) != 2 || f[1] != "0.00" {
		t.Fatalf("40%% needs no water to reach 40%% and cannot reach 46%%: %q", lines[1])
	}
	r = run("table", "--of", "water", "--csv", "--from", "60%", "--to", "60%", "--down-to", "40%, 70%")
	code(t, r, cli.OK)
	if !strings.Contains(r.out, "60.00,51.") || !strings.HasSuffix(strings.TrimSpace(r.out), ",") {
		t.Fatalf("got %q", r.out)
	}
	r = run("table", "--of", "density", "--json", "--from", "40%", "--to", "40%", "--temps", "20 C")
	code(t, r, cli.OK)
	if !strings.Contains(r.out, `"20.0 C": 948`) {
		t.Fatalf("got %s", r.out)
	}
	for _, args := range [][]string{{"table", "--of", "colour"}, {"table", "--of", "water", "--down-to", "x"},
		{"table", "--of", "density", "--temps", "x C"}} {
		if r := run(args...); r.code != cli.Usage {
			t.Fatalf("%v: got %d %q", args, r.code, r.err)
		}
	}
	r = run("table", "--of", "water", "--json", "--from", "50%", "--to", "50%", "--down-to", "40%, 60%")
	code(t, r, cli.OK)
	if strings.Contains(r.out, "to 60.0%") {
		t.Fatal("no water raises a strength")
	}
}
