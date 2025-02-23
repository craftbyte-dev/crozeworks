package mature_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cask"
	"github.com/craftbyte-dev/crozeworks/climate"
	"github.com/craftbyte-dev/crozeworks/mature"
	"github.com/craftbyte-dev/crozeworks/strength"
)

func place(t *testing.T, where, store string, floor int) mature.Place {
	t.Helper()
	y, err := climate.Named(where)
	if err != nil {
		t.Fatal(err)
	}
	s, err := climate.StoreNamed(store)
	if err != nil {
		t.Fatal(err)
	}
	return mature.Place{Year: y, Store: s, Floor: floor, Start: 100}
}

func TestFromSoaksOnlyANewCask(t *testing.T) {
	e, _ := cask.Named("barrel")
	fresh := mature.From(e.Cask, e.Stave, 1)
	refill := mature.From(e.Cask, e.Stave, 2)
	near(t, fresh.Volume, e.Volume(), 1e-9, "volume")
	near(t, fresh.Surface, e.Surface(), 1e-9, "surface")
	if fresh.Soak < 3.5 || fresh.Soak > 6 {
		t.Fatalf("a new barrel soaks up %v litres", fresh.Soak)
	}
	if refill.Soak != 0 {
		t.Fatal("a refill is already wet")
	}
}

func TestSoakIsTakenEarly(t *testing.T) {
	e, _ := cask.Named("barrel")
	fresh := mature.From(e.Cask, e.Stave, 1)
	refill := mature.From(e.Cask, e.Stave, 2)
	fill := strength.FromStrength(195, 0.625)
	air := mature.Steady(12, 0.75)
	a, err := mature.Evaporate(fresh, fill, air, mature.DefaultRates, 120, 60)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := mature.Evaporate(refill, fill, air, mature.DefaultRates, 120, 60)
	gap := b[2].Volume() - a[2].Volume()
	near(t, gap, fresh.Soak, 0.4, "the soak shows as extra loss")
	if a[1].Soaked < 0.8*fresh.Soak || a[2].Soaked > fresh.Soak {
		t.Fatalf("soaked %v then %v of %v", a[1].Soaked, a[2].Soaked, fresh.Soak)
	}
	near(t, a[2].Strength(), b[2].Strength(), 0.002, "the wood drinks spirit whole")
}

func TestPlaceAir(t *testing.T) {
	top := place(t, "kentucky", "rickhouse", 6)
	ground := place(t, "kentucky", "rickhouse", 0)
	if err := top.Validate(); err != nil {
		t.Fatal(err)
	}
	fill := strength.FromStrength(195, 0.625)
	c := mature.Cask{Volume: 199.6, Surface: 1.8}
	hi, err := mature.Evaporate(c, fill, top.Air(), mature.DefaultRates, 4*365, 365)
	if err != nil {
		t.Fatal(err)
	}
	lo, _ := mature.Evaporate(c, fill, ground.Air(), mature.DefaultRates, 4*365, 365)
	if hi[4].Strength() <= lo[4].Strength() || hi[4].Volume() >= lo[4].Volume() {
		t.Fatalf("the top floor runs hotter and stronger: top %v %v ground %v %v",
			hi[4].Strength(), hi[4].Volume(), lo[4].Strength(), lo[4].Volume())
	}
	if hi[4].Strength() <= 0.625 {
		t.Fatal("upper floors of a rickhouse gain proof")
	}
	scot := place(t, "speyside", "dunnage", 0)
	sc, _ := mature.Evaporate(c, fill, scot.Air(), mature.DefaultRates, 10*365, 365)
	if sc[10].Strength() >= 0.625 {
		t.Fatal("a Scotch cask loses strength")
	}
	loss := 1 - sc[10].Volume()/fill.Volume(20)
	if loss < 0.1 || loss > 0.25 {
		t.Fatalf("ten years in a dunnage store lost %v", loss)
	}
}

func TestPlaceValidate(t *testing.T) {
	p := place(t, "islay", "dunnage", 30)
	if err := p.Validate(); err == nil || !strings.Contains(err.Error(), "not in a dunnage store") {
		t.Fatalf("got %v", err)
	}
	p = place(t, "islay", "dunnage", 0)
	p.Year.Temp[0] = 99
	if err := p.Validate(); err == nil {
		t.Fatal("bad climate accepted")
	}
}
