package regauge_test

import (
	"math"
	"testing"
	"time"

	"github.com/craftbyte-dev/crozeworks/regauge"
	"github.com/craftbyte-dev/crozeworks/warehouse"
)

func load(t *testing.T) warehouse.File {
	t.Helper()
	f, err := warehouse.Load("../../examples/kilnbrae.json")
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func byID(t *testing.T, f warehouse.File, id string) warehouse.Cask {
	t.Helper()
	for _, c := range f.Casks {
		if c.ID == id {
			return c
		}
	}
	t.Fatalf("no cask %s", id)
	return warehouse.Cask{}
}

var on = time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)

func TestSpanArithmetic(t *testing.T) {
	s := regauge.Span{From: on, To: on.AddDate(2, 0, 0), Start: 200, Actual: 180, Expected: 192}
	near(t, s.Days(), 730, 0, "days")
	near(t, s.Excess(), 12/(730/365.25), 1e-9, "excess a year")
	near(t, s.Ratio(), 20.0/8, 1e-12, "ratio")
	if !math.IsInf((regauge.Span{Start: 10, Expected: 10, Actual: 9}).Ratio(), 1) {
		t.Fatal("no expected loss")
	}
	if (regauge.Span{From: on, To: on}).Excess() != 0 {
		t.Fatal("no time, no excess")
	}
}

func TestJudge(t *testing.T) {
	l := regauge.DefaultLimits
	base := regauge.Span{From: on, To: on.AddDate(1, 0, 0), Start: 200, Expected: 196}
	cases := map[float64]regauge.Verdict{195: regauge.Sound, 190: regauge.Leaking, 199: regauge.Suspect, 194.5: regauge.Sound}
	for actual, want := range cases {
		s := base
		s.Actual = actual
		if got := l.Judge(s); got != want {
			t.Fatalf("actual %v: %v, want %v", actual, got, want)
		}
	}
	for _, v := range []regauge.Verdict{regauge.Sound, regauge.Leaking, regauge.Suspect} {
		if v.String() == "" {
			t.Fatal("verdict name")
		}
	}
}

func TestSpansFromTheExample(t *testing.T) {
	f := load(t)
	sound := byID(t, f, "KB-0412")
	spans, err := regauge.Spans(f, sound, on, sound.Type.Stave)
	if err != nil {
		t.Fatal(err)
	}
	if len(spans) != 2 {
		t.Fatalf("two gauges make two spans, got %d", len(spans))
	}
	if !spans[0].From.Equal(sound.Filled) || spans[0].Start != sound.Volume || spans[1].Start != 449 {
		t.Fatalf("spans %+v", spans)
	}
	if v, _ := regauge.DefaultLimits.JudgeCask(spans); v != regauge.Sound {
		t.Fatalf("KB-0412 loses about the angels' share: %v %+v", v, spans)
	}
	leaky := byID(t, f, "KB-0413")
	spans, _ = regauge.Spans(f, leaky, on, leaky.Type.Stave)
	v, worst := regauge.DefaultLimits.JudgeCask(spans)
	if v != regauge.Leaking || worst.Actual != 371 {
		t.Fatalf("KB-0413 lost 75 litres in its second five years: %v %+v", v, worst)
	}
	none := byID(t, f, "KB-0689")
	spans, _ = regauge.Spans(f, none, on, none.Type.Stave)
	if len(spans) != 0 {
		t.Fatal("no gauges, no spans")
	}
	early, _ := regauge.Spans(f, sound, time.Date(2015, 1, 1, 0, 0, 0, 0, time.UTC), sound.Type.Stave)
	if len(early) != 1 {
		t.Fatalf("only gauges up to the date count: %d", len(early))
	}
}

func TestJudgeCaskPrefersLeaksToSuspects(t *testing.T) {
	l := regauge.DefaultLimits
	year := on.AddDate(1, 0, 0)
	suspect := regauge.Span{From: on, To: year, Start: 200, Expected: 196, Actual: 199}
	leak := regauge.Span{From: on, To: year, Start: 200, Expected: 196, Actual: 185}
	if v, s := l.JudgeCask([]regauge.Span{suspect, leak}); v != regauge.Leaking || s.Actual != 185 {
		t.Fatalf("got %v %+v", v, s)
	}
	if v, _ := l.JudgeCask([]regauge.Span{suspect}); v != regauge.Suspect {
		t.Fatal("suspect alone")
	}
	if v, _ := l.JudgeCask(nil); v != regauge.Sound {
		t.Fatal("no spans")
	}
}
