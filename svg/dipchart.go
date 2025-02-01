package svg

import "fmt"

// DipChart draws a dip chart: contents up the side against the wet dip along the bottom,
// with a dashed line at each quarter full so a gauger can read the chart at a glance.
func DipChart(title string, wet, contents []float64, depthUnit, volumeUnit string) string {
	d := New(720, 460)
	d.Title(title)
	if len(wet) == 0 || len(wet) != len(contents) {
		d.Text(360, 230, "middle", "no dips to draw")
		return d.String()
	}
	maxWet, full := wet[len(wet)-1], contents[len(contents)-1]
	c := Axes(d, 70, 50, 620, 340, 0, maxWet, 0, full, "wet dip, "+depthUnit, "contents, "+volumeUnit)
	quarter := Style{Stroke: "#b08d57", Width: 1, Dash: "4 3"}
	for q := 1; q <= 3; q++ {
		v := full * float64(q) / 4
		// the dip for this volume, read off the chart by straight lines between its points
		for i := 1; i < len(contents); i++ {
			if contents[i] >= v {
				f := (v - contents[i-1]) / (contents[i] - contents[i-1])
				x := wet[i-1] + f*(wet[i]-wet[i-1])
				c.Doc.Line(c.X(0), c.Y(v), c.X(x), c.Y(v), quarter)
				c.Doc.Line(c.X(x), c.Y(v), c.X(x), c.Y(0), quarter)
				c.Doc.Text(c.X(x)+4, c.Y(v)-4, "start", fmt.Sprintf("%d/4", q))
				break
			}
		}
	}
	c.Series(wet, contents, Style{Stroke: "#7a3e12", Width: 2.5})
	return d.String()
}
