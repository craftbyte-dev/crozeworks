package climate_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/climate"
)

func near(t *testing.T, got, want, tol float64, what string) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("%s: got %v, want %v (within %v)", what, got, want, tol)
	}
}

func TestVapourPressures(t *testing.T) {
	near(t, climate.WaterVapour(20), 2.339, 0.01, "water at 20 C")
	near(t, climate.WaterVapour(100), 101.3, 0.3, "water boils at 100 C")
	near(t, climate.EthanolVapour(20), 5.83, 0.05, "ethanol at 20 C")
	near(t, climate.EthanolVapour(78.3), 101.3, 0.5, "ethanol boils at 78 C")
	if climate.EthanolVapour(15) <= climate.WaterVapour(15) {
		t.Fatal("ethanol is the more volatile")
	}
}

func TestPresetsAreValid(t *testing.T) {
	list := climate.Presets()
	if len(list) < 8 {
		t.Fatalf("only %d presets", len(list))
	}
	for i, y := range list {
		if err := y.Validate(); err != nil {
			t.Fatalf("%s: %v", y.Name, err)
		}
		if i > 0 && list[i-1].Name >= y.Name {
			t.Fatal("presets not in order")
		}
		if y.Where == "" {
			t.Fatalf("%s has no place", y.Name)
		}
	}
}

func TestNamed(t *testing.T) {
	y, err := climate.Named(" Kentucky ")
	if err != nil || y.Name != "kentucky" {
		t.Fatalf("got %v %v", y.Name, err)
	}
	if y.Mean() < 12 || y.Mean() > 15 || y.MeanHumidity() < 0.65 {
		t.Fatalf("kentucky mean %v %v", y.Mean(), y.MeanHumidity())
	}
	_, err = climate.Named("mars")
	if err == nil || !strings.Contains(err.Error(), "barbados, cognac") {
		t.Fatalf("got %v", err)
	}
}

func TestValidate(t *testing.T) {
	y, _ := climate.Named("islay")
	y.Temp[3] = 60
	if err := y.Validate(); err == nil || !strings.Contains(err.Error(), "month 4") {
		t.Fatalf("got %v", err)
	}
	y, _ = climate.Named("islay")
	y.Humidity[11] = 1.2
	if err := y.Validate(); err == nil || !strings.Contains(err.Error(), "month 12") {
		t.Fatalf("got %v", err)
	}
}

func TestAtRunsBetweenMonths(t *testing.T) {
	y, _ := climate.Named("kentucky")
	month := 365.25 / 12
	tm, h := y.At(month / 2)
	near(t, tm, 0, 1e-9, "middle of January")
	near(t, h, 0.70, 1e-9, "humidity")
	tm, _ = y.At(month)
	near(t, tm, 1, 1e-9, "half way to February")
	tm, _ = y.At(0)
	near(t, tm, 1, 1e-9, "new year between December and January")
	a, _ := y.At(-10)
	b, _ := y.At(355.25)
	near(t, a, b, 1e-9, "days wrap round")
	summer, _ := y.At(200)
	if summer < 23 {
		t.Fatalf("July in Kentucky %v", summer)
	}
}

func TestStores(t *testing.T) {
	for _, s := range climate.Stores() {
		got, err := climate.StoreNamed(strings.ToUpper(s.Name))
		if err != nil || got != s {
			t.Fatalf("%s: %v", s.Name, err)
		}
	}
	if s, err := climate.StoreNamed("bodega"); err != nil || s.Name != "solera" {
		t.Fatalf("bodega: %v %v", s, err)
	}
	if _, err := climate.StoreNamed("cave"); err == nil {
		t.Fatal("cave accepted")
	}
}

func TestInside(t *testing.T) {
	y, _ := climate.Named("kentucky")
	rick, _ := climate.StoreNamed("rickhouse")
	dun, _ := climate.StoreNamed("dunnage")
	top := rick.Inside(y, 6, 200)
	ground := rick.Inside(y, 0, 200)
	if top.Temp <= ground.Temp+4 || top.Humidity >= ground.Humidity {
		t.Fatalf("the top of a rickhouse bakes in summer: %+v %+v", top, ground)
	}
	dlo, dhi := dun.Range(y, 0)
	rlo, rhi := rick.Range(y, 0)
	if dhi-dlo >= rhi-rlo {
		t.Fatal("a dunnage store damps the year more")
	}
	d := dun.Inside(y, 0, 200)
	if d.Humidity <= ground.Humidity {
		t.Fatal("dunnage is damper")
	}
	near(t, (dlo+dhi)/2, y.Mean(), 1.5, "the store keeps the year's mean")
	if a := rick.Inside(y, 0, 15); a.Humidity < 0.1 || a.Humidity > 0.99 {
		t.Fatalf("humidity out of bounds %v", a)
	}
}
