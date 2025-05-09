package stock

import (
	"fmt"
	"time"

	"github.com/craftbyte-dev/crozeworks/warehouse"
)

// Point is the warehouse's stock on one date of a forecast.
type Point struct {
	Date    time.Time
	Casks   int
	Volume  float64 // litres at 20 C
	Alcohol float64 // litres of pure alcohol
	// Lost and LostAlcohol are what the angels took since the point before, in litres and
	// litres of pure alcohol, counting only casks held at both points.
	Lost, LostAlcohol float64
}

// Forecast follows the warehouse's stock from a date for some years, a point a year,
// with no casks bottled or added. A cask filled after the date joins the forecast when it
// is filled.
func Forecast(f warehouse.File, from time.Time, years int) ([]Point, error) {
	if years < 1 || years > 50 {
		return nil, fmt.Errorf("forecast 1 to 50 years, not %d", years)
	}
	var out []Point
	prev := map[string]Estimate{}
	for y := 0; y <= years; y++ {
		on := from.AddDate(y, 0, 0)
		es, err := All(f, on)
		if err != nil {
			return nil, err
		}
		p := Point{Date: on}
		now := map[string]Estimate{}
		for _, e := range es {
			p.Casks++
			p.Volume += e.Volume
			p.Alcohol += e.Alcohol()
			now[e.Cask.ID] = e
			if before, ok := prev[e.Cask.ID]; ok {
				p.Lost += before.Volume - e.Volume
				p.LostAlcohol += before.Alcohol() - e.Alcohol()
			}
		}
		out = append(out, p)
		prev = now
	}
	return out, nil
}

// Share is the share of the stock's alcohol the angels took over a forecast, counting
// casks held throughout.
func Share(points []Point) float64 {
	if len(points) < 2 || points[0].Alcohol == 0 {
		return 0
	}
	lost := 0.0
	for _, p := range points[1:] {
		lost += p.LostAlcohol
	}
	return lost / points[0].Alcohol
}
