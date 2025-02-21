// Package climate describes the air a cask spends its years in.
//
// What leaves a cask through the wood is driven by vapour pressure: water goes when the
// air outside is drier than the spirit, alcohol always goes, and both go faster when warm.
// A climate here is a year of monthly mean temperatures and humidities around a warehouse,
// and a warehouse turns that into the air at each floor: thick stone and earth floors
// damp the swings and keep the damp in, tall metal clad racked stores let the top floors
// bake in summer.
package climate

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// WaterVapour is the saturated vapour pressure of water at a temperature, kPa, by
// Antoine's equation.
func WaterVapour(t float64) float64 {
	return math.Pow(10, 8.07131-1730.63/(233.426+t)) * 0.133322
}

// EthanolVapour is the saturated vapour pressure of ethanol at a temperature, kPa, by
// Antoine's equation.
func EthanolVapour(t float64) float64 {
	return math.Pow(10, 8.20417-1642.89/(230.300+t)) * 0.133322
}

// Year is a year of monthly means, January first.
type Year struct {
	Name     string
	Where    string
	Temp     [12]float64 // C
	Humidity [12]float64 // relative, 0 to 1
}

// presets are judged warehouse year round figures for some places spirit is matured: the
// air around the warehouse, which its build then damps.
var presets = []Year{
	{Name: "speyside", Where: "north east Scotland",
		Temp:     [12]float64{4, 4, 6, 8, 11, 13, 15, 14.5, 12.5, 9.5, 6.5, 4.5},
		Humidity: [12]float64{.88, .86, .83, .80, .78, .78, .79, .80, .83, .86, .88, .89}},
	{Name: "islay", Where: "the Scottish west coast",
		Temp:     [12]float64{5.5, 5, 6, 7.5, 10, 12, 13.5, 14, 12.5, 10.5, 8, 6.5},
		Humidity: [12]float64{.88, .87, .85, .83, .82, .83, .85, .85, .86, .87, .88, .88}},
	{Name: "kentucky", Where: "central Kentucky",
		Temp:     [12]float64{0, 2, 7, 13, 18, 23, 25, 24, 20, 14, 8, 2},
		Humidity: [12]float64{.70, .68, .65, .63, .68, .70, .72, .73, .72, .68, .70, .72}},
	{Name: "tennessee", Where: "middle Tennessee",
		Temp:     [12]float64{3, 5, 10, 15, 20, 24, 26, 26, 22, 16, 10, 5},
		Humidity: [12]float64{.70, .67, .64, .62, .68, .71, .73, .73, .72, .68, .69, .71}},
	{Name: "cognac", Where: "the Charente",
		Temp:     [12]float64{6, 7, 10, 12, 16, 19, 21, 21, 18, 14, 9, 6},
		Humidity: [12]float64{.88, .85, .80, .77, .77, .75, .73, .74, .78, .85, .88, .89}},
	{Name: "jerez", Where: "the sherry triangle, Andalusia",
		Temp:     [12]float64{11, 12, 14, 16, 19, 23, 26, 27, 24, 20, 15, 12},
		Humidity: [12]float64{.77, .74, .69, .66, .63, .59, .55, .57, .61, .68, .74, .78}},
	{Name: "barbados", Where: "the Caribbean",
		Temp:     [12]float64{26, 26, 26.5, 27, 28, 28, 28, 28, 28, 27.5, 27, 26.5},
		Humidity: [12]float64{.76, .74, .72, .72, .74, .77, .78, .78, .79, .80, .79, .78}},
	{Name: "taiwan", Where: "north east Taiwan",
		Temp:     [12]float64{16, 16, 18, 21, 24, 27, 29, 28, 27, 23, 20, 17},
		Humidity: [12]float64{.85, .86, .85, .83, .82, .81, .78, .79, .80, .82, .84, .85}},
	{Name: "tasmania", Where: "southern Tasmania",
		Temp:     [12]float64{17, 17, 15.5, 13, 10.5, 8.5, 8, 8.5, 10, 12, 14, 16},
		Humidity: [12]float64{.65, .67, .70, .74, .80, .82, .82, .78, .72, .68, .66, .64}},
}

// Presets lists the built in climates by name.
func Presets() []Year {
	out := append([]Year(nil), presets...)
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Named finds a built in climate.
func Named(name string) (Year, error) {
	n := strings.ToLower(strings.TrimSpace(name))
	for _, y := range presets {
		if y.Name == n {
			return y, nil
		}
	}
	var names []string
	for _, y := range Presets() {
		names = append(names, y.Name)
	}
	return Year{}, fmt.Errorf("no climate %q (%s)", name, strings.Join(names, ", "))
}

// Validate refuses a year that cannot be air.
func (y Year) Validate() error {
	for m := 0; m < 12; m++ {
		if math.IsNaN(y.Temp[m]) || y.Temp[m] < -30 || y.Temp[m] > 45 {
			return fmt.Errorf("month %d: %.1f C is not warehouse air", m+1, y.Temp[m])
		}
		if !(y.Humidity[m] > 0.05) || y.Humidity[m] > 1 {
			return fmt.Errorf("month %d: humidity %.0f%% is not air", m+1, y.Humidity[m]*100)
		}
	}
	return nil
}

// Mean is the year's mean temperature.
func (y Year) Mean() float64 {
	s := 0.0
	for _, t := range y.Temp {
		s += t
	}
	return s / 12
}

// MeanHumidity is the year's mean relative humidity.
func (y Year) MeanHumidity() float64 {
	s := 0.0
	for _, h := range y.Humidity {
		s += h
	}
	return s / 12
}

// At is the temperature and humidity on a day of the year, from 0, found by running
// straight between the middles of the months.
func (y Year) At(day float64) (temp, humidity float64) {
	const month = 365.25 / 12
	d := math.Mod(day, 365.25)
	if d < 0 {
		d += 365.25
	}
	pos := d/month - 0.5 // 0 at the middle of January
	i := int(math.Floor(pos))
	f := pos - float64(i)
	a, b := (i%12+12)%12, ((i+1)%12+12)%12
	return y.Temp[a] + f*(y.Temp[b]-y.Temp[a]), y.Humidity[a] + f*(y.Humidity[b]-y.Humidity[a])
}
