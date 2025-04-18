// Package properties checks laws that must hold for any input, over many random ones from
// fixed seeds. The vatting law is also run against a planted fault, a vat that makes
// alcohol, which it must catch: a law that passes a broken function proves nothing.
package properties

import (
	"math"
	"math/rand"
	"testing"

	"github.com/craftbyte-dev/crozeworks/blend"
	"github.com/craftbyte-dev/crozeworks/cask"
	"github.com/craftbyte-dev/crozeworks/hoop"
	"github.com/craftbyte-dev/crozeworks/stave"
	"github.com/craftbyte-dev/crozeworks/strength"
)

const trials = 300

// randomCask is a cask of any proportions that validates.
func randomCask(r *rand.Rand) cask.Cask {
	for {
		c := cask.Cask{Length: 0.3 + r.Float64()*1.2, Bilge: 0.3 + r.Float64()*0.8, Shape: cask.Shape(r.Intn(5))}
		c.Head = c.Bilge * (0.65 + r.Float64()*0.35)
		if c.Validate() == nil {
			return c
		}
	}
}

// vatLaw is that a vatting holds exactly the alcohol poured in, and that its volume
// falls short of the parts by the shrink it reports.
func vatLaw(vat func([]blend.Part) (blend.Result, error), r *rand.Rand) (bool, string) {
	for i := 0; i < trials; i++ {
		n := 1 + r.Intn(6)
		var parts []blend.Part
		alcohol, poured := 0.0, 0.0
		for j := 0; j < n; j++ {
			p := blend.Part{Name: "p", Litres: 1 + r.Float64()*500, Strength: r.Float64() * 0.95, Age: r.Float64() * 9000}
			parts = append(parts, p)
			alcohol += p.Litres * p.Strength
			poured += p.Litres
		}
		res, err := vat(parts)
		if err != nil {
			return false, err.Error()
		}
		if math.Abs(res.Alcohol-alcohol) > 1e-6*alcohol+1e-9 {
			return false, "alcohol not conserved"
		}
		if math.Abs(poured-res.Shrink-res.Litres) > 1e-6 || res.Shrink < -1e-9 {
			return false, "volume and shrink disagree"
		}
	}
	return true, ""
}

func TestVattingConservesAlcohol(t *testing.T) {
	if ok, why := vatLaw(blend.Vat, rand.New(rand.NewSource(1))); !ok {
		t.Fatal(why)
	}
	// a vat that adds volumes and ignores the shrink must fail the law
	plain := func(parts []blend.Part) (blend.Result, error) {
		r, err := blend.Vat(parts)
		r.Alcohol = 0
		for _, p := range parts {
			r.Alcohol += p.Litres * p.Strength * 1.01
		}
		return r, err
	}
	if ok, _ := vatLaw(plain, rand.New(rand.NewSource(1))); ok {
		t.Fatal("the vat law passed a vat that makes alcohol")
	}
}

func TestReductionHitsItsTarget(t *testing.T) {
	r := rand.New(rand.NewSource(2))
	for i := 0; i < trials; i++ {
		from := 0.3 + r.Float64()*0.65
		to := from * (0.2 + r.Float64()*0.8)
		litres := 1 + r.Float64()*1000
		water, result, err := blend.Water(litres, from, to)
		if err != nil {
			t.Fatal(err)
		}
		m := strength.FromStrength(litres, from)
		m.Water += water / 1000 * strength.WaterDensity(20)
		if math.Abs(m.Strength()-to) > 1e-7 || math.Abs(m.Volume(20)-result) > 1e-4*result {
			t.Fatalf("%v l at %v to %v: got %v at %v", litres, from, to, m.Volume(20), m.Strength())
		}
		if water < result-litres-1e-9 {
			t.Fatalf("water %v is less than the volumes differ by", water)
		}
	}
}

func TestStrengthCorrectionRoundTrips(t *testing.T) {
	r := rand.New(rand.NewSource(3))
	for i := 0; i < trials; i++ {
		abv := 0.05 + r.Float64()*0.85
		temp := -5 + r.Float64()*40
		a, err := strength.Apparent(abv, temp)
		if err != nil {
			continue // off the tables at the very ends
		}
		back, err := strength.True(a, temp)
		if err != nil || math.Abs(back-abv) > 1e-6 {
			t.Fatalf("%v at %v C: %v back to %v (%v)", abv, temp, a, back, err)
		}
	}
}

func TestVolumeGrowsWithEveryMeasure(t *testing.T) {
	r := rand.New(rand.NewSource(4))
	for i := 0; i < trials; i++ {
		c := randomCask(r)
		v := c.Volume()
		for _, grow := range []func(*cask.Cask){
			func(k *cask.Cask) { k.Length *= 1.05 },
			func(k *cask.Cask) { k.Bilge *= 1.02 },
			func(k *cask.Cask) { k.Head = math.Min(k.Bilge, k.Head*1.02) },
		} {
			bigger := c
			grow(&bigger)
			if bigger.Validate() == nil && bigger.Volume() < v-1e-9 {
				t.Fatalf("%+v shrank to %+v", c, bigger)
			}
		}
		if math.Abs(c.Integrated()-v) > 1e-3*v {
			t.Fatalf("%+v: formula %v, integrated %v", c, v, c.Integrated())
		}
	}
}

func TestStavesCloseTheRingExactly(t *testing.T) {
	r := rand.New(rand.NewSource(5))
	for i := 0; i < trials; i++ {
		c := randomCask(r)
		thick := 0.02 + r.Float64()*0.02
		if thick > c.Head/4 {
			continue
		}
		widths := make([]float64, 120)
		for j := range widths {
			widths[j] = 0.04 + r.Float64()*0.06
		}
		p, err := stave.Fit(c, widths, thick, 0.03)
		if err != nil {
			t.Fatal(err)
		}
		ring, _ := stave.Rings(c, thick)
		if math.Abs(p.Covered()-ring) > 1e-9 {
			t.Fatalf("%+v: covered %v of %v", c, p.Covered(), ring)
		}
		if p.Staves[len(p.Staves)-1].Bilge < 0.03-1e-12 && len(p.Staves) > 1 {
			t.Fatalf("a sliver closes the ring: %v", p.Staves[len(p.Staves)-1].Bilge)
		}
	}
}

func TestHoopsSeatWhereTheyWereMadeFor(t *testing.T) {
	r := rand.New(rand.NewSource(6))
	for i := 0; i < trials; i++ {
		c := randomCask(r)
		if c.Bilge-c.Head < 0.01 {
			continue
		}
		at := c.Length / 2 * (0.2 + r.Float64()*0.75)
		d := 2 * hoop.Outside(c, 0.027, at)
		seat, err := hoop.Seat(c, 0.027, 0.03, d)
		if err != nil {
			t.Fatal(err)
		}
		if math.Abs(seat-at) > 1e-6 {
			t.Fatalf("%+v: a hoop made for %v seats at %v", c, at, seat)
		}
	}
}
