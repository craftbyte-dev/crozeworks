package strength

import (
	"fmt"
	"math"
)

// Reference is the temperature strengths are stated at, in degrees Celsius.
const Reference = 20.0

// WaterDensity is the density of air free water at a temperature, kg/m3, by Tanaka's
// formula (0 to 40 C).
func WaterDensity(t float64) float64 {
	const a1, a2, a3, a4, a5 = -3.983035, 301.797, 522528.9, 69.34881, 999.974950
	return a5 * (1 - (t+a1)*(t+a1)*(t+a2)/(a3*(t+a4)))
}

// EthanolDensity is the density of pure ethanol at a temperature, kg/m3: 789.24 at 20 C,
// falling about 0.85 a degree.
func EthanolDensity(t float64) float64 { return 789.24 - 0.855*(t-Reference) }

// Contraction is the share of the separate volumes lost when ethanol and water mix, at an
// unmixed ethanol volume share phi. Half and half shrink by about 3.6 percent, and the
// loss leans a little towards the stronger side, as the tables show.
func Contraction(phi float64) float64 {
	if phi <= 0 || phi >= 1 {
		return 0
	}
	return 0.144 * phi * (1 - phi) * (1 + 0.3*(phi-0.5))
}

// Mix is a quantity of spirit held as its masses of ethanol and water, kg, which are what
// is conserved when spirits are blended, reduced or lose water through the wood.
type Mix struct {
	Ethanol, Water float64
}

// FromStrength is the mix in a volume of spirit, litres measured at 20 C, at a strength
// by volume.
func FromStrength(litres, abv float64) Mix {
	if litres <= 0 {
		return Mix{}
	}
	ve := litres * abv
	sum := litres
	for i := 0; i < 50; i++ {
		next := litres / (1 - Contraction(ve/sum))
		if math.Abs(next-sum) < 1e-12 {
			break
		}
		sum = next
	}
	return Mix{
		Ethanol: ve / 1000 * EthanolDensity(Reference),
		Water:   (sum - ve) / 1000 * WaterDensity(Reference),
	}
}

// Volume is the volume of the mix at a temperature, litres.
func (m Mix) Volume(t float64) float64 {
	ve := m.Ethanol / EthanolDensity(t) * 1000
	vw := m.Water / WaterDensity(t) * 1000
	if ve+vw == 0 {
		return 0
	}
	return (ve + vw) * (1 - Contraction(ve/(ve+vw)))
}

// Strength is the mix's strength by volume at 20 C.
func (m Mix) Strength() float64 {
	v := m.Volume(Reference)
	if v == 0 {
		return 0
	}
	return m.Ethanol / EthanolDensity(Reference) * 1000 / v
}

// ByWeight is the share of the mix's mass that is ethanol.
func (m Mix) ByWeight() float64 {
	if m.Ethanol+m.Water == 0 {
		return 0
	}
	return m.Ethanol / (m.Ethanol + m.Water)
}

// Mass is the mix's whole mass, kg.
func (m Mix) Mass() float64 { return m.Ethanol + m.Water }

// Alcohol is the mix's litres of pure alcohol at 20 C.
func (m Mix) Alcohol() float64 { return m.Ethanol / EthanolDensity(Reference) * 1000 }

// Add pours two mixes together.
func (m Mix) Add(o Mix) Mix { return Mix{Ethanol: m.Ethanol + o.Ethanol, Water: m.Water + o.Water} }

// Scale takes a share of the mix, as drawing off part of a cask does.
func (m Mix) Scale(f float64) Mix { return Mix{Ethanol: m.Ethanol * f, Water: m.Water * f} }

// Density is the density of spirit at a strength by volume and a temperature, kg/m3.
func Density(abv, t float64) float64 {
	m := FromStrength(1000, abv)
	return m.Mass() / m.Volume(t) * 1000
}

// CheckTemperature refuses a temperature the densities are not good for.
func CheckTemperature(t float64) error {
	if t < -10 || t > 40 {
		return fmt.Errorf("%.1f C is outside the -10 to 40 C the densities are good for", t)
	}
	return nil
}

// FromDensity is the strength by volume of spirit of a density at a temperature, found
// by bisection since density falls steadily as strength rises.
func FromDensity(rho, t float64) (float64, error) {
	if err := CheckTemperature(t); err != nil {
		return 0, err
	}
	lo, hi := 0.0, 1.0
	if rho > Density(lo, t)+1e-9 || rho < Density(hi, t)-1e-9 {
		return 0, fmt.Errorf("%.2f kg/m3 at %.1f C is not between water and pure ethanol", rho, t)
	}
	for i := 0; i < 60; i++ {
		mid := (lo + hi) / 2
		if Density(mid, t) > rho {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (lo + hi) / 2, nil
}
