package stock_test

import (
	"math"
	"testing"
	"time"

	"github.com/craftbyte-dev/crozeworks/stock"
)

func TestBookBalances(t *testing.T) {
	f := load(t)
	from := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	b, err := stock.Account(f, from, on)
	if err != nil {
		t.Fatal(err)
	}
	got := b.Opening.Alcohol + b.Receipts.Alcohol - b.Samples.Alcohol - b.Losses.Alcohol
	if math.Abs(got-b.Closing.Alcohol) > 1e-9 {
		t.Fatalf("the book does not balance: %v against %v", got, b.Closing.Alcohol)
	}
	if b.Receipts.Litres != 61 {
		t.Fatalf("one octave of 61 litres came in during 2024: %v", b.Receipts.Litres)
	}
	if math.Abs(b.Samples.Litres-0.7) > 1e-12 {
		t.Fatalf("two samples, 0.2 and 0.5 litres, were drawn in the period: %v", b.Samples.Litres)
	}
	if len(b.Lines) != 14 {
		t.Fatalf("%d lines", len(b.Lines))
	}
	// a damp dunnage store loses one to three percent of its alcohol a year
	if r := b.LossRate(); r < 0.01 || r > 0.035 {
		t.Fatalf("loss rate %v", r)
	}
	for _, l := range b.Lines {
		sum := l.Opening.Alcohol + l.Receipt.Alcohol - l.Samples.Alcohol - l.Loss.Alcohol
		if math.Abs(sum-l.Closing.Alcohol) > 1e-9 {
			t.Fatalf("%s does not balance", l.Cask)
		}
		if l.Opening.Alcohol > 0 && l.Receipt.Alcohol > 0 {
			t.Fatalf("%s was both held and received", l.Cask)
		}
	}
}

func TestBookShowsTheLeak(t *testing.T) {
	f := load(t)
	b, err := stock.Account(f, time.Date(2014, 11, 21, 0, 0, 0, 0, time.UTC), time.Date(2019, 11, 22, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	var leak, sound stock.Line
	for _, l := range b.Lines {
		switch l.Cask {
		case "KB-0413":
			leak = l
		case "KB-0412":
			sound = l
		}
	}
	if leak.Loss.Litres < 1.5*sound.Loss.Litres || leak.Loss.Litres-sound.Loss.Litres < 30 {
		t.Fatalf("the leaker lost %v litres, the sound butt %v", leak.Loss.Litres, sound.Loss.Litres)
	}
}

func TestBookMistakes(t *testing.T) {
	f := load(t)
	if _, err := stock.Account(f, on, on); err == nil {
		t.Fatal("an empty period")
	}
	if (stock.Book{}).LossRate() != 0 {
		t.Fatal("an empty book")
	}
}
