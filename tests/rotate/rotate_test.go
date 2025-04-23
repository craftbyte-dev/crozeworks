package rotate_test

import (
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/crozeworks/rotate"
	"github.com/craftbyte-dev/crozeworks/warehouse"
)

var on = time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)

func load(t *testing.T, path string) warehouse.File {
	t.Helper()
	f, err := warehouse.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestDoseRunsHotterUpstairs(t *testing.T) {
	f := load(t, "../../examples/hollow-fork.json")
	byID := map[string]warehouse.Cask{}
	for _, c := range f.Casks {
		byID[c.ID] = c
	}
	top := rotate.Dose(f, byID["C-19-0101"], on)
	ground := rotate.Dose(f, byID["C-19-0611"], on)
	if top <= ground*1.3 {
		t.Fatalf("the top floor of a rickhouse matures far faster: %v against %v", top, ground)
	}
	age := byID["C-19-0611"].Age(on) / 365.25
	if ground < age*0.6 || ground > age*1.6 {
		t.Fatalf("the ground floor of a Kentucky rickhouse is near 15 C on average: %v in %v years", ground, age)
	}
	if rotate.Dose(f, byID["C-19-0611"], byID["C-19-0611"].Filled) != 0 {
		t.Fatal("no maturing on the day of filling")
	}
}

func TestPlanPairsFastWithSlow(t *testing.T) {
	f := load(t, "../../examples/hollow-fork.json")
	swaps, err := rotate.Plan(f, on, 0.5)
	if err != nil {
		t.Fatal(err)
	}
	if len(swaps) == 0 {
		t.Fatal("the 2019 batch spreads over three floors and should be evened")
	}
	s := swaps[0]
	if s.Batch != 2019 || s.Fast.ID != "C-19-0101" && s.Fast.ID != "C-19-0102" || s.Slow.ID != "C-19-0611" {
		t.Fatalf("got %s and %s from %d", s.Fast.ID, s.Slow.ID, s.Batch)
	}
	if s.Gap() < 0.5 || s.Fast.At.Floor == s.Slow.At.Floor {
		t.Fatalf("swap %+v", s)
	}
	used := map[string]bool{}
	for _, sw := range swaps {
		for _, id := range []string{sw.Fast.ID, sw.Slow.ID} {
			if used[id] {
				t.Fatalf("%s is moved twice", id)
			}
			used[id] = true
		}
	}
}

func TestPlanLeavesEvenBatchesAlone(t *testing.T) {
	f := load(t, "../../examples/kilnbrae.json")
	swaps, err := rotate.Plan(f, on, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(swaps) != 0 {
		t.Fatalf("a dunnage store matures evenly: %+v", swaps)
	}
	if _, err := rotate.Plan(f, on, -1); err == nil || !strings.Contains(err.Error(), "negative") {
		t.Fatalf("got %v", err)
	}
}
