package mature_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/mature"
)

func TestAdd(t *testing.T) {
	a := mature.Extract{Day: 10, Colour: 20, Cleaned: 0.5}
	b := mature.Extract{Day: 5, Colour: 7, Contents: 9, Cleaned: 0.5}
	c := a.Add(b)
	if c.Day != 15 || c.Colour != 27 || c.Contents != 9 || c.Cleaned != 0.75 {
		t.Fatalf("got %+v", c)
	}
}

func TestFinishingInASherryOctave(t *testing.T) {
	air := mature.Steady(9.5, 0.88)
	hogshead := oak(t, "american white", "char 3", 2, "bourbon")
	octave := oak(t, "spanish european", "medium", 2, "sherry")
	octave.Ratio = 134
	stages := []mature.Stage{{Wood: hogshead, Air: air, Days: 3653}, {Wood: octave, Air: air, Days: 365}}
	lines, err := mature.Finishing(stages, 0.635, 365.25)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 12 || lines[0].Colour != 0 {
		t.Fatalf("ten years and one, with the fill: %d lines", len(lines))
	}
	before, after := lines[10], lines[11]
	if after.Contents <= before.Contents+20 {
		t.Fatalf("a year in a sherry octave adds plenty of sherry: %v then %v", before.Contents, after.Contents)
	}
	if after.Colour <= before.Colour || after.Day <= before.Day {
		t.Fatal("finishing adds colour and time")
	}
	for i := 1; i < len(lines); i++ {
		if lines[i].Colour < lines[i-1].Colour {
			t.Fatalf("colour fell at line %d", i)
		}
	}
	shares, err := mature.Shares(stages, 0.635)
	if err != nil {
		t.Fatal(err)
	}
	if len(shares) != 2 || shares[0].Add(shares[1]).Colour-after.Colour > 1e-9 || after.Colour-shares[0].Add(shares[1]).Colour > 1e-9 {
		t.Fatalf("the shares add up to the whole: %+v", shares)
	}
}

func TestFinishingMistakes(t *testing.T) {
	air := mature.Steady(10, 0.8)
	w := oak(t, "american white", "char 3", 1, "none")
	if _, err := mature.Finishing(nil, 0.6, 30); err == nil {
		t.Fatal("no casks")
	}
	if _, err := mature.Finishing([]mature.Stage{{Wood: w, Air: air}}, 0.6, 30); err == nil || !strings.Contains(err.Error(), "no time") {
		t.Fatalf("got %v", err)
	}
	bad := oak(t, "red", "", 1, "none")
	if _, err := mature.Finishing([]mature.Stage{{Wood: bad, Air: air, Days: 10}}, 0.6, 30); err == nil || !strings.Contains(err.Error(), "cask 1") {
		t.Fatalf("got %v", err)
	}
	if _, err := mature.Shares([]mature.Stage{{Wood: bad, Air: air, Days: 10}}, 0.6); err == nil {
		t.Fatal("shares of a bad cask")
	}
}
