package hoop_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/hoop"
)

func TestSeatIsWhereTheDiameterMatches(t *testing.T) {
	c := barrel()
	for _, z := range []float64{0.05, 0.2, 0.4, 0.43} {
		d := 2 * hoop.Outside(c, 0.027, z)
		at, err := hoop.Seat(c, 0.027, 0.03, d)
		if err != nil {
			t.Fatal(err)
		}
		near(t, at, z, 1e-6, "seat")
	}
}

func TestSeatRefusesHoopsThatDoNotFit(t *testing.T) {
	c := barrel()
	if _, err := hoop.Seat(c, 0.027, 0.03, 0.7); err == nil || !strings.Contains(err.Error(), "slips over") {
		t.Fatalf("got %v", err)
	}
	if _, err := hoop.Seat(c, 0.027, 0.03, 0.5); err == nil || !strings.Contains(err.Error(), "will not start") {
		t.Fatalf("got %v", err)
	}
}

func TestDriveTakesLongerNearTheBilge(t *testing.T) {
	c := barrel()
	head, err := hoop.Drive(c, 0.027, 0.42, 0.002)
	if err != nil {
		t.Fatal(err)
	}
	bilge, err := hoop.Drive(c, 0.027, 0.14, 0.002)
	if err != nil {
		t.Fatal(err)
	}
	if bilge <= head {
		t.Fatalf("2 mm takes %v m at the bilge hoop and %v m at the head hoop", bilge, head)
	}
	at := 0.42 - head
	near(t, 2*hoop.Outside(c, 0.027, at), 2*hoop.Outside(c, 0.027, 0.42)+0.002, 1e-9, "tighter by 2 mm")
	zero, _ := hoop.Drive(c, 0.027, 0.3, 0)
	near(t, zero, 0, 1e-9, "no tightening, no drive")
}

func TestDriveCannotPassTheBilge(t *testing.T) {
	c := barrel()
	if _, err := hoop.Drive(c, 0.027, 0.14, 0.03); err == nil || !strings.Contains(err.Error(), "rise only") {
		t.Fatalf("got %v", err)
	}
	if _, err := hoop.Drive(c, 0.027, 0.3, -1); err == nil {
		t.Fatal("negative tightening accepted")
	}
}

func TestMakeFor(t *testing.T) {
	c := barrel()
	d, err := hoop.MakeFor(c, 0.027, 0.03, 0.4, 0.02)
	if err != nil {
		t.Fatal(err)
	}
	at, err := hoop.Seat(c, 0.027, 0.03, d)
	if err != nil {
		t.Fatal(err)
	}
	near(t, at, 0.42, 1e-6, "starts 20 mm nearer the head")
	if _, err := hoop.MakeFor(c, 0.027, 0.03, 0.4, 0.2); err == nil {
		t.Fatal("drive past the stave ends accepted")
	}
}

func TestShrink(t *testing.T) {
	c := barrel()
	d, err := hoop.Shrink(c, 0.027, 0.42, 0.005)
	if err != nil {
		t.Fatal(err)
	}
	if d <= 0 || d > 0.05 {
		t.Fatalf("drive %v", d)
	}
	if _, err := hoop.Shrink(c, 0.027, 0.42, 0.3); err == nil {
		t.Fatal("thirty percent shrinkage accepted")
	}
	if _, err := hoop.Shrink(c, 0.027, 0.14, 0.05); err == nil {
		t.Fatal("bilge hoop cannot take up five percent")
	}
}

func TestOrder(t *testing.T) {
	hs := hoop.Standard(barrel(), 0.03, 0.04, 0.0018)
	got := hoop.Order(hs)
	want := []string{"head hoop at the first end", "quarter hoop at the first end",
		"bilge hoops, once the staves are bent", "quarter hoop at the second end", "head hoop at the second end"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("got %v", got)
	}
}
