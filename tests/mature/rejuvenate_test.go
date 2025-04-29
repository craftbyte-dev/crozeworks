package mature_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/mature"
)

func TestTreatmentNamed(t *testing.T) {
	for in, want := range map[string]string{"rechar": "rechar", "STR": "str", "shave": "str", "toast": "toast",
		"shave, toast and rechar": "str"} {
		got, err := mature.TreatmentNamed(in)
		if err != nil || got.Name != want {
			t.Fatalf("%q: %v %v", in, got.Name, err)
		}
	}
	if _, err := mature.TreatmentNamed("paint"); err == nil || !strings.Contains(err.Error(), "rechar, str, toast") {
		t.Fatalf("got %v", err)
	}
}

func TestTreatmentWakesATiredCask(t *testing.T) {
	tired := oak(t, "american white", "char 3", 4, "bourbon")
	if a := tired.Activity(); a > 0.2 {
		t.Fatalf("a fourth fill is mostly spent: %v", a)
	}
	str, _ := mature.TreatmentNamed("str")
	woken, err := tired.Treat(str)
	if err != nil {
		t.Fatal(err)
	}
	rechar, _ := mature.TreatmentNamed("rechar")
	recharred, _ := tired.Treat(rechar)
	if !(woken.Activity() > recharred.Activity() && recharred.Activity() > tired.Activity()) {
		t.Fatalf("activities %v %v %v", woken.Activity(), recharred.Activity(), tired.Activity())
	}
	if woken.Finish.String() != "medium toast, char 3" {
		t.Fatalf("finish %q", woken.Finish)
	}
	air := mature.Steady(10, 0.85)
	before := last(t, tired, air, 0.635, 6)
	after := last(t, woken, air, 0.635, 6)
	if after.Colour <= 2*before.Colour {
		t.Fatalf("shaving and recharring should more than double the colour: %v then %v", before.Colour, after.Colour)
	}
	if after.Contents != 0 || recharred.Burnt != 0.7 {
		t.Fatalf("contents %v burnt %v", after.Contents, recharred.Burnt)
	}
	twice, _ := recharred.Treat(rechar)
	if twice.Restored <= recharred.Restored || twice.Restored >= 1 {
		t.Fatalf("a second rechar brings back part of what is left: %v", twice.Restored)
	}
}

func TestTreatRefusesABadFinish(t *testing.T) {
	w := oak(t, "american white", "char 3", 2, "bourbon")
	if _, err := w.Treat(mature.Treatment{Name: "odd", Finish: "burnt"}); err == nil {
		t.Fatal("a bad finish accepted")
	}
}
