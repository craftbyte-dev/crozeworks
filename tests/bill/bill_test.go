package bill_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/bill"
	"github.com/craftbyte-dev/crozeworks/cask"
	"github.com/craftbyte-dev/crozeworks/wood"
)

func spec(t *testing.T, name string, count int) bill.Spec {
	t.Helper()
	e, err := cask.Named(name)
	if err != nil {
		t.Fatal(err)
	}
	return bill.Spec{Entry: e, Count: count, Boards: 4, Ends: 0.03, Iron: 0.038, IronT: 0.0018, Method: wood.Sawn,
		Log: wood.Log{Diameter: 0.6, Length: 4, Sapwood: 0.03, Core: 0.04}, Spoilage: 0.05}
}

func TestBillForABarrel(t *testing.T) {
	b, err := bill.Draw(spec(t, "barrel", 1))
	if err != nil {
		t.Fatal(err)
	}
	if b.Staves != 34 || b.HeadBoards != 8 || b.Rivets != 18 {
		t.Fatalf("32 staves and five percent spoilt, two heads of four boards: %+v", b)
	}
	if b.IronMass < 4 || b.IronMass > 9 || b.Oak < 0.04 || b.Oak > 0.07 || b.Hours < 3 || b.Hours > 4 {
		t.Fatalf("got %+v", b)
	}
	if b.Logs <= 0 || b.Logs > 1 {
		t.Fatalf("a barrel takes part of a log: %v", b.Logs)
	}
}

func TestBillScalesWithTheCount(t *testing.T) {
	one, _ := bill.Draw(spec(t, "hogshead", 1))
	hundred, err := bill.Draw(spec(t, "hogshead", 100))
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(hundred.IronLength-100*one.IronLength) > 1e-6 || math.Abs(hundred.Oak-100*one.Oak) > 1e-9 {
		t.Fatal("iron and oak scale with the count")
	}
	if hundred.Staves > 100*one.Staves {
		t.Fatal("rounding up the spoilt staves once costs no more than a hundred times")
	}
}

func TestRivedTakesMoreLogs(t *testing.T) {
	sawn := spec(t, "barrique", 50)
	rived := sawn
	rived.Method = wood.Rived
	a, _ := bill.Draw(sawn)
	b, err := bill.Draw(rived)
	if err != nil {
		t.Fatal(err)
	}
	if b.Logs <= 1.5*a.Logs {
		t.Fatalf("splitting takes far more logs: %v against %v", b.Logs, a.Logs)
	}
}

func TestBillMistakes(t *testing.T) {
	cases := []struct {
		mod  func(*bill.Spec)
		want string
	}{
		{func(s *bill.Spec) { s.Count = 0 }, "make 1 to"},
		{func(s *bill.Spec) { s.Spoilage = 0.9 }, "spoilage"},
		{func(s *bill.Spec) { s.Iron = 0 }, "hoop iron"},
		{func(s *bill.Spec) { s.Staves = 4 }, "not a cask"},
		{func(s *bill.Spec) { s.Boards = 20 }, "use 1 to 9"},
		{func(s *bill.Spec) { s.Log.Diameter = 0.25 }, "the logs"},
		{func(s *bill.Spec) { s.Ends = 0.5 }, "off the cask"},
	}
	for _, c := range cases {
		s := spec(t, "barrel", 1)
		c.mod(&s)
		if _, err := bill.Draw(s); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("want %q, got %v", c.want, err)
		}
	}
}
