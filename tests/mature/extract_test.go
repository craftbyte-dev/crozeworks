package mature_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/mature"
	"github.com/craftbyte-dev/crozeworks/wood"
)

func oak(t *testing.T, species, finish string, fill int, seasons string) mature.Wood {
	t.Helper()
	s, err := wood.Named(species)
	if err != nil {
		t.Fatal(err)
	}
	f, err := wood.ParseFinish(finish)
	if err != nil {
		t.Fatal(err)
	}
	return mature.Wood{Species: s, Finish: f, Fill: fill, Seasons: seasons, Ratio: 92}
}

func last(t *testing.T, w mature.Wood, air mature.Air, abv float64, years float64) mature.Extract {
	t.Helper()
	out, err := mature.Draw(w, air, abv, int(years*365.25), 365.25)
	if err != nil {
		t.Fatal(err)
	}
	return out[len(out)-1]
}

func TestDepletionAndWarmth(t *testing.T) {
	near(t, mature.Depletion(1), 1, 0, "first fill")
	near(t, mature.Depletion(2), 0.52, 0.01, "second fill keeps about half")
	near(t, mature.Depletion(0), 1, 0, "no fill counts as the first")
	near(t, mature.Warmth(25), 2, 1e-12, "ten degrees doubles")
	near(t, mature.Warmth(15), 1, 0, "the reference")
}

func TestExtractionRisesAndLevelsOff(t *testing.T) {
	w := oak(t, "american white", "char 3", 1, "none")
	out, err := mature.Draw(w, mature.Steady(15, 0.8), 0.635, int(20*365.25), 365.25)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 21 || out[0].Colour != 0 {
		t.Fatalf("%d lines, first %+v", len(out), out[0])
	}
	for i := 1; i < len(out); i++ {
		gain := out[i].Colour - out[i-1].Colour
		if gain <= 0 {
			t.Fatalf("colour fell in year %d", i)
		}
		if i > 1 && gain >= out[i-1].Colour-out[i-2].Colour {
			t.Fatalf("each year gives less than the one before, year %d", i)
		}
	}
	if out[20].Colour > 240 {
		t.Fatalf("colour cannot pass its potential: %v", out[20].Colour)
	}
	if out[2].Cleaned < 0.8 {
		t.Fatalf("a char 3 barrel cleans new make in about two years: %v", out[2].Cleaned)
	}
}

func TestWarmCasksAndSmallCasksWorkFaster(t *testing.T) {
	w := oak(t, "american white", "char 3", 1, "none")
	cool := last(t, w, mature.Steady(10, 0.85), 0.635, 3)
	warm := last(t, w, mature.Steady(25, 0.65), 0.635, 3)
	if warm.Vanillin <= cool.Vanillin*1.5 {
		t.Fatalf("warm %v cool %v", warm.Vanillin, cool.Vanillin)
	}
	small := w
	small.Ratio = 140
	q := last(t, small, mature.Steady(10, 0.85), 0.635, 3)
	if q.Colour <= cool.Colour {
		t.Fatal("a quarter cask colours faster")
	}
}

func TestRefillsGiveLessButCarryTheirContents(t *testing.T) {
	air := mature.Steady(10, 0.85)
	first := last(t, oak(t, "spanish european", "medium", 1, "none"), air, 0.635, 8)
	refill := last(t, oak(t, "spanish european", "medium", 2, "sherry"), air, 0.635, 8)
	third := last(t, oak(t, "spanish european", "medium", 3, "sherry"), air, 0.635, 8)
	if !(first.Colour > refill.Colour && refill.Colour > third.Colour) {
		t.Fatal("each fill gives less")
	}
	if first.Contents != 0 || refill.Contents <= third.Contents || refill.Contents < 90 {
		t.Fatalf("contents %v %v %v", first.Contents, refill.Contents, third.Contents)
	}
}

func TestStrengthSteersWhatComesOut(t *testing.T) {
	w := oak(t, "french sessile", "medium plus", 1, "none")
	air := mature.Steady(14, 0.8)
	strong := last(t, w, air, 0.7, 4)
	weak := last(t, w, air, 0.5, 4)
	if strong.Vanillin <= weak.Vanillin || strong.Tannin >= weak.Tannin {
		t.Fatalf("strong %+v weak %+v", strong, weak)
	}
}

func TestSpeciesAndFinishShowThrough(t *testing.T) {
	air := mature.Steady(15, 0.8)
	am := last(t, oak(t, "american white", "char 2", 1, "none"), air, 0.62, 4)
	eu := last(t, oak(t, "european", "char 2", 1, "none"), air, 0.62, 4)
	if am.Lactone <= eu.Lactone || am.Tannin >= eu.Tannin {
		t.Fatal("American oak is sweeter and lighter in tannin")
	}
	raw := last(t, oak(t, "american white", "none", 1, "none"), air, 0.62, 4)
	if raw.Cleaned >= am.Cleaned || raw.Colour >= am.Colour {
		t.Fatal("char cleans and colours")
	}
}

func TestDrawRefusesNonsense(t *testing.T) {
	air := mature.Steady(15, 0.8)
	w := oak(t, "american white", "char 3", 1, "none")
	cases := []struct {
		w        mature.Wood
		abv      float64
		days     int
		interval float64
		want     string
	}{
		{oak(t, "american white", "", 1, "beer"), 0.6, 10, 1, "no previous contents"},
		{mature.Wood{Species: w.Species, Fill: 1}, 0.6, 10, 1, "surface"},
		{mature.Wood{Species: w.Species, Ratio: 92}, 0.6, 10, 1, "first fill is 1"},
		{oak(t, "red", "", 1, ""), 0.6, 10, 1, "will not hold spirit"},
		{w, 0.6, -1, 1, "whole days"},
		{w, 0.95, 10, 1, "between 20 and 90"},
	}
	for _, c := range cases {
		_, err := mature.Draw(c.w, air, c.abv, c.days, c.interval)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%+v: got %v", c, err)
		}
	}
}
