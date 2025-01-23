package cask_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cask"
)

func TestEveryStandardHoldsItsNominal(t *testing.T) {
	for _, e := range cask.Catalogue() {
		if err := e.Validate(); err != nil {
			t.Fatalf("%s: %v", e.Name, err)
		}
		v := e.Volume()
		if v < e.Nominal*0.98 || v > e.Nominal*1.02 {
			t.Fatalf("%s holds %.1f litres, nominal %.1f", e.Name, v, e.Nominal)
		}
		if e.Stave <= 0 || e.Tare <= 0 || e.Wood == "" || e.Use == "" {
			t.Fatalf("%s lacks a figure: %+v", e.Name, e)
		}
	}
}

func TestCatalogueIsSmallestFirst(t *testing.T) {
	list := cask.Catalogue()
	if len(list) < 10 {
		t.Fatalf("only %d sizes", len(list))
	}
	for i := 1; i < len(list); i++ {
		if list[i].Nominal < list[i-1].Nominal {
			t.Fatalf("%s before %s", list[i-1].Name, list[i].Name)
		}
	}
	if list[0].Name != "firkin" {
		t.Fatalf("smallest is %s", list[0].Name)
	}
	// the catalogue handed out is a copy
	list[0].Name = "changed"
	if cask.Catalogue()[0].Name != "firkin" {
		t.Fatal("catalogue changed through its copy")
	}
}

func TestNamesAndAliasesAreUnique(t *testing.T) {
	seen := map[string]string{}
	for _, e := range cask.Catalogue() {
		for _, n := range append([]string{e.Name}, e.Aliases...) {
			if other, ok := seen[n]; ok {
				t.Fatalf("%q names both %s and %s", n, other, e.Name)
			}
			seen[n] = e.Name
			got, err := cask.Named(strings.ToUpper(n))
			if err != nil || got.Name != e.Name {
				t.Fatalf("%q found %q, %v", n, got.Name, err)
			}
		}
	}
}

func TestNamedListsTheChoices(t *testing.T) {
	_, err := cask.Named("tun")
	if err == nil || !strings.Contains(err.Error(), "barrel, barrique, butt") {
		t.Fatalf("got %v", err)
	}
}

func TestSmallerCasksHaveMoreSurface(t *testing.T) {
	list := cask.Catalogue()
	first, last := list[0], list[len(list)-1]
	if first.SurfaceRatio() < 2*last.SurfaceRatio() {
		t.Fatalf("firkin %v drum %v", first.SurfaceRatio(), last.SurfaceRatio())
	}
}

func TestNearest(t *testing.T) {
	cases := map[float64]string{190: "barrel", 240: "hogshead", 480: "puncheon", 40: "firkin", 900: "drum"}
	for v, want := range cases {
		if got := cask.Nearest(v).Name; got != want {
			t.Fatalf("Nearest(%v) = %s, want %s", v, got, want)
		}
	}
}
