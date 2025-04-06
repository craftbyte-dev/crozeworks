package svg_test

import (
	"encoding/xml"
	"io"
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cask"
	"github.com/craftbyte-dev/crozeworks/svg"
)

// wellFormed parses a drawing as XML and fails on any error.
func wellFormed(t *testing.T, doc string) {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader(doc))
	for {
		_, err := dec.Token()
		if err == io.EOF {
			return
		}
		if err != nil {
			t.Fatalf("not well formed: %v\n%s", err, doc)
		}
	}
}

func TestNice(t *testing.T) {
	cases := []struct {
		span float64
		n    int
		want float64
	}{
		{100, 5, 20}, {580, 8, 100}, {199.6, 6, 50}, {1, 4, 0.25}, {0.58, 8, 0.1}, {7, 7, 1},
		{0, 5, 1}, {-3, 5, 1}, {10, 0, 1}, {math.Inf(1), 3, 1},
	}
	for _, c := range cases {
		if got := svg.Nice(c.span, c.n); math.Abs(got-c.want) > 1e-12 {
			t.Fatalf("Nice(%v, %d) = %v, want %v", c.span, c.n, got, c.want)
		}
	}
}

func TestLabel(t *testing.T) {
	cases := []struct {
		v, step float64
		want    string
	}{{100, 20, "100"}, {0.25, 0.25, "0.25"}, {-0.0000001, 0.5, "0.0"}, {1.5, 0.5, "1.5"}}
	for _, c := range cases {
		if got := svg.Label(c.v, c.step); got != c.want {
			t.Fatalf("Label(%v, %v) = %q, want %q", c.v, c.step, got, c.want)
		}
	}
}

func TestPrimitives(t *testing.T) {
	d := svg.New(100, 50)
	d.Title("a <title> & more")
	d.Line(0, 0, 10, 10, svg.Style{Stroke: "red", Width: 1.5, Dash: "2 2"})
	d.Rect(1, 1, -5, 3, svg.Style{Fill: "blue"})
	d.Circle(5, 5, 2, svg.Style{})
	d.Poly([]float64{0, 1}, []float64{0, 1}, true, svg.Style{Stroke: "black"})
	d.Poly([]float64{0, 1}, []float64{0, 1}, false, svg.Style{Stroke: "black"})
	d.Text(1, 1, "middle", "x < y")
	out := d.String()
	wellFormed(t, out)
	for _, want := range []string{`width="100"`, `stroke-dasharray="2 2"`, `width="0"`, "<polygon", "<polyline",
		"a &lt;title&gt; &amp; more", "x &lt; y", `stroke-width="1.5"`} {
		if !strings.Contains(out, want) {
			t.Fatalf("lacks %q:\n%s", want, out)
		}
	}
}

func TestAxesWidenToWholeTicks(t *testing.T) {
	d := svg.New(400, 300)
	c := svg.Axes(d, 50, 20, 300, 200, 0, 580, 0, 199.6, "dip", "litres")
	if c.X0 != 0 || c.X1 != 600 || c.Y1 != 200 {
		t.Fatalf("got %v %v %v", c.X0, c.X1, c.Y1)
	}
	if c.X(0) != 50 || c.X(600) != 350 || c.Y(0) != 220 || c.Y(200) != 20 {
		t.Fatal("mapping")
	}
	e := svg.Axes(svg.New(10, 10), 0, 0, 10, 10, 5, 5, 3, 2, "", "")
	if !(e.X1 > e.X0 && e.Y1 > e.Y0) {
		t.Fatal("an empty range must still make a chart")
	}
}

func TestDipChart(t *testing.T) {
	wet := []float64{0, 100, 200, 300, 400, 500, 580}
	litres := []float64{0, 12, 40, 100, 160, 188, 199.6}
	out := svg.DipChart("barrel on its side", wet, litres, "mm", "l")
	wellFormed(t, out)
	for _, want := range []string{"barrel on its side", "wet dip, mm", "contents, l", "1/4", "2/4", "3/4", "#7a3e12"} {
		if !strings.Contains(out, want) {
			t.Fatalf("lacks %q", want)
		}
	}
	empty := svg.DipChart("nothing", nil, nil, "mm", "l")
	wellFormed(t, empty)
	if !strings.Contains(empty, "no dips to draw") {
		t.Fatal("empty chart")
	}
}

func TestProfile(t *testing.T) {
	e, err := cask.Named("barrel")
	if err != nil {
		t.Fatal(err)
	}
	hoops := []svg.Band{{At: 0.43, Width: 0.038}, {At: 0.34, Width: 0.038}, {At: 0.14, Width: 0.0475}}
	out := svg.Profile("barrel", e.Cask, 0.027, 0.03, hoops, 0.3)
	wellFormed(t, out)
	for _, want := range []string{"barrel", "#d9a441", "#a0703c", "#555555", "829 mm inside, 580 mm bilge"} {
		if !strings.Contains(out, want) {
			t.Fatalf("lacks %q", want)
		}
	}
	// two stave sides, two heads, a spirit fill and twelve hoop sides
	if n := strings.Count(out, "<polygon"); n != 15 {
		t.Fatalf("%d polygons", n)
	}
	dry := svg.Profile("empty", e.Cask, 0.027, 0.03, nil, -1)
	wellFormed(t, dry)
	if strings.Contains(dry, "#d9a441") {
		t.Fatal("an empty cask shows no spirit")
	}
}

func TestPanels(t *testing.T) {
	years := []float64{0, 1, 2, 3}
	out := svg.Panels("a cask over three years", "years", []svg.Panel{
		{YLabel: "litres", Series: []svg.Series{{Name: "volume", X: years, Y: []float64{200, 196, 192, 188}}}},
		{YLabel: "index", Series: []svg.Series{
			{Name: "colour", X: years, Y: []float64{0, 40, 70, 90}},
			{Name: "tannin", Colour: "#123456", X: years, Y: []float64{0, 20, 30, 35}},
		}},
	})
	wellFormed(t, out)
	for _, want := range []string{"a cask over three years", "litres", "index", "volume", "colour", "tannin",
		"#123456", svg.Palette[0], "years"} {
		if !strings.Contains(out, want) {
			t.Fatalf("lacks %q", want)
		}
	}
	if n := strings.Count(out, "<polyline"); n != 3 {
		t.Fatalf("%d lines", n)
	}
	empty := svg.Panels("nothing", "x", nil)
	wellFormed(t, empty)
	if !strings.Contains(empty, "nothing to draw") {
		t.Fatal("empty")
	}
	flat := svg.Panels("flat", "x", []svg.Panel{{YLabel: "y", Series: []svg.Series{{Name: "a", X: []float64{1}}}}})
	wellFormed(t, flat)
}

func TestMap(t *testing.T) {
	floors := []svg.FloorPlan{
		{Floor: 0, Marks: []svg.Mark{{Rick: "A", Tier: 1, Position: 1, Label: "1", Band: 0},
			{Rick: "A", Tier: 2, Position: 1, Label: "2", Band: 1}, {Rick: "B", Tier: 1, Position: 3, Label: "3", Band: 9}}},
		{Floor: 1},
	}
	bands := []svg.Key{{Name: "young", Colour: "#d9a441"}, {Name: "old", Colour: "#7a3e12"}}
	out := svg.Map("Warehouse <3>", floors, bands)
	wellFormed(t, out)
	for _, want := range []string{"Warehouse &lt;3&gt;", "floor 0", "floor 1", "rick A", "rick B", "empty", "young",
		"#7a3e12", "#999999"} {
		if !strings.Contains(out, want) {
			t.Fatalf("lacks %q", want)
		}
	}
	if strings.Index(out, "floor 1") > strings.Index(out, "floor 0") {
		t.Fatal("the top floor is drawn first")
	}
	if n := strings.Count(out, "<circle"); n != 5 {
		t.Fatalf("three casks and two legend marks, got %d circles", n)
	}
}
