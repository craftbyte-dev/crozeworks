package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cli"
)

func TestGaugeByMeasures(t *testing.T) {
	r := run("gauge", "--length", "830mm", "--bilge", "580mm", "--head", "500mm")
	code(t, r, cli.OK)
	contains(t, r, "cask: 830 mm long inside", "as an arc", "spheroid", "cone", "mean diameter", "cm2 for each litre")
	lines := strings.Split(r.out, "\n")
	marked := 0
	for _, l := range lines {
		if strings.HasSuffix(strings.TrimSpace(l), "<") {
			marked++
			if !strings.Contains(l, "arc") {
				t.Fatalf("marked the wrong shape: %q", l)
			}
		}
	}
	if marked != 1 {
		t.Fatalf("%d shapes marked", marked)
	}
}

func TestGaugeNamedAndReshaped(t *testing.T) {
	r := run("gauge", "--cask", "butt", "--shape", "spheroid")
	code(t, r, cli.OK)
	contains(t, r, "butt: 1120 mm", "as a spheroid")
	r = run("gauge", "--cask", "barrel", "--bilge", "600 mm")
	code(t, r, cli.OK)
	contains(t, r, "600 mm at the bilge")
}

func TestGaugeFromOutside(t *testing.T) {
	r := run("gauge", "--outside", "--length", "35in", "--bilge", "25in", "--head", "21.9in",
		"--stave", "27mm", "--head-thickness", "27.5mm", "--chime", "2mm", "--units", "us")
	code(t, r, cli.OK)
	contains(t, r, "32.68 in long inside", "us gal")
	r = run("gauge", "--outside", "--length", "35in", "--bilge", "25in", "--head", "21.9in")
	if r.code != cli.Usage || !strings.Contains(r.err, "needs --stave") {
		t.Fatalf("got %d %q", r.code, r.err)
	}
	r = run("gauge", "--outside", "--cask", "barrel")
	if r.code != cli.Usage || !strings.Contains(r.err, "not a standard") {
		t.Fatalf("got %d %q", r.code, r.err)
	}
}

func TestGaugeJSON(t *testing.T) {
	r := run("gauge", "--cask", "hogshead", "--json")
	code(t, r, cli.OK)
	var doc map[string]any
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	by := doc["by_shape_l"].(map[string]any)
	if len(by) != 5 || by["arc"].(float64) != doc["volume_l"].(float64) {
		t.Fatalf("got %v", doc)
	}
}

func TestGaugeMistakes(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"gauge"}, "name a standard --cask"},
		{[]string{"gauge", "--cask", "tun"}, "no standard cask"},
		{[]string{"gauge", "--cask", "barrel", "--shape", "pear"}, "no cask shape"},
		{[]string{"gauge", "--length", "830", "--bilge", "580mm", "--head", "500mm"}, "needs a unit"},
		{[]string{"gauge", "--cask", "barrel", "--units", "furlongs"}, "--units"},
		{[]string{"gauge", "--outside", "--length", "35in", "--bilge", "25in", "--head", "21in",
			"--stave", "x", "--head-thickness", "1in", "--chime", "0in"}, "--stave"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != cli.Usage || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: got %d %q", c.args, r.code, r.err)
		}
	}
	r := run("gauge", "--length", "830mm", "--bilge", "580mm", "--head", "700mm")
	if r.code != cli.Failed || !strings.Contains(r.err, "wider than the bilge") {
		t.Fatalf("got %d %q", r.code, r.err)
	}
	r = run("gauge", "--outside", "--length", "35in", "--bilge", "25in", "--head", "21in",
		"--stave", "12in", "--head-thickness", "1in", "--chime", "0in")
	if r.code != cli.Failed || !strings.Contains(r.err, "no cask") {
		t.Fatalf("got %d %q", r.code, r.err)
	}
}

func TestGaugeAndDipDraw(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cask.svg")
	r := run("gauge", "--cask", "puncheon", "--svg", path)
	code(t, r, cli.OK)
	raw, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(raw), "<svg") || strings.Contains(string(raw), "wet dip") {
		t.Fatalf("drawing %v %q", err, raw)
	}
	r = run("dip", "--cask", "puncheon", "--wet", "500mm", "--svg", path)
	code(t, r, cli.OK)
	raw, _ = os.ReadFile(path)
	if !strings.Contains(string(raw), "puncheon with a wet dip of 500 mm") {
		t.Fatal("dip drawing has no level")
	}
	r = run("dip", "--cask", "puncheon", "--wet", "500mm", "--position", "head", "--svg", path)
	if r.code != cli.Usage || !strings.Contains(r.err, "lying bung up") {
		t.Fatalf("got %d %q", r.code, r.err)
	}
	r = run("gauge", "--cask", "puncheon", "--stave", "x", "--svg", path)
	if r.code != cli.Usage {
		t.Fatalf("got %d %q", r.code, r.err)
	}
}
