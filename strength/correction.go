package strength

import "fmt"

// GlassExpansion is the cubic expansion of hydrometer glass a degree. A warm hydrometer
// is a little bigger and floats a little higher, which reads as denser spirit.
const GlassExpansion = 2.5e-5

// Apparent is what an alcoholometer scaled at 20 C reads in spirit of a true strength by
// volume at a temperature. Warm spirit is thinner and the instrument sinks further,
// reading stronger than the spirit is; cold spirit reads weaker.
func Apparent(abv, t float64) (float64, error) {
	if err := CheckTemperature(t); err != nil {
		return 0, err
	}
	indicated := Density(abv, t) * (1 + GlassExpansion*(t-Reference))
	return FromDensity(indicated, Reference)
}

// True is the strength by volume at 20 C of spirit in which an alcoholometer reads an
// apparent strength at a temperature. It is the correction a gauger looks up in the
// tables before stating a strength.
func True(apparent, t float64) (float64, error) {
	if err := CheckTemperature(t); err != nil {
		return 0, err
	}
	if apparent < 0 || apparent > 1 {
		return 0, fmt.Errorf("a reading of %s is not between 0 and 100 percent", Percent(apparent))
	}
	indicated := Density(apparent, Reference)
	actual := indicated / (1 + GlassExpansion*(t-Reference))
	abv, err := FromDensity(actual, t)
	if err != nil {
		return 0, fmt.Errorf("a reading of %s at %.1f C is off the tables", Percent(apparent), t)
	}
	return abv, nil
}

// VolumeAt20 converts a volume of spirit of a true strength measured at a temperature to
// the volume it would fill at 20 C, as duty is charged.
func VolumeAt20(litres, abv, t float64) (float64, error) {
	if err := CheckTemperature(t); err != nil {
		return 0, err
	}
	unit := FromStrength(1, abv)
	return litres / unit.Volume(t), nil
}

// Reading is a strength taken with an alcoholometer and a thermometer.
type Reading struct {
	Apparent    float64 // what the alcoholometer showed, by volume
	Temperature float64 // C
}

// Correct is the reading's true strength at 20 C, and how far the reading was out.
func (r Reading) Correct() (abv, offset float64, err error) {
	abv, err = True(r.Apparent, r.Temperature)
	if err != nil {
		return 0, 0, err
	}
	return abv, r.Apparent - abv, nil
}

// Row is one line of a correction table: the true strength for each temperature for an
// apparent reading.
type Row struct {
	Apparent float64
	True     []float64 // by temperature, NaN where off the tables
}

// Table builds a correction table over readings and temperatures, as printed on a
// gauger's card.
func Table(readings, temperatures []float64) ([]Row, error) {
	for _, t := range temperatures {
		if err := CheckTemperature(t); err != nil {
			return nil, err
		}
	}
	rows := make([]Row, 0, len(readings))
	for _, r := range readings {
		row := Row{Apparent: r, True: make([]float64, len(temperatures))}
		for i, t := range temperatures {
			v, err := True(r, t)
			if err != nil {
				return nil, err
			}
			row.True[i] = v
		}
		rows = append(rows, row)
	}
	return rows, nil
}
