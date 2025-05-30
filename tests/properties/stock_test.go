package properties

import (
	"math"
	"math/rand"
	"testing"
	"time"

	"github.com/craftbyte-dev/crozeworks/solera"
	"github.com/craftbyte-dev/crozeworks/stock"
	"github.com/craftbyte-dev/crozeworks/warehouse"
)

func example(t *testing.T) warehouse.File {
	t.Helper()
	f, err := warehouse.Load("../../examples/kilnbrae.json")
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// randomDay is a day between 2010 and 2030.
func randomDay(r *rand.Rand) time.Time {
	return time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, r.Intn(20*365))
}

// bookLaw is that a stock book balances for any period: what was held, plus what came in,
// less what was drawn and lost, is what is held at the end.
func bookLaw(account func(warehouse.File, time.Time, time.Time) (stock.Book, error), f warehouse.File, r *rand.Rand) (bool, string) {
	for i := 0; i < 25; i++ {
		a, b := randomDay(r), randomDay(r)
		if !b.After(a) {
			a, b = b, a.AddDate(0, 0, 1)
		}
		book, err := account(f, a, b)
		if err != nil {
			return false, err.Error()
		}
		left := book.Opening.Alcohol + book.Receipts.Alcohol - book.Samples.Alcohol - book.Losses.Alcohol
		if math.Abs(left-book.Closing.Alcohol) > 1e-6 {
			return false, "the book does not balance"
		}
		if book.Losses.Litres < -0.5 {
			return false, "the casks gained spirit"
		}
	}
	return true, ""
}

func TestStockBooksBalance(t *testing.T) {
	f := example(t)
	if ok, why := bookLaw(stock.Account, f, rand.New(rand.NewSource(7))); !ok {
		t.Fatal(why)
	}
	// a book that forgets the receipts must fail the law
	forgetful := func(f warehouse.File, a, b time.Time) (stock.Book, error) {
		book, err := stock.Account(f, a, b)
		book.Losses.Alcohol += book.Receipts.Alcohol
		book.Receipts = stock.Amount{}
		book.Closing.Alcohol += 1
		return book, err
	}
	if ok, _ := bookLaw(forgetful, f, rand.New(rand.NewSource(7))); ok {
		t.Fatal("the book law passed a book that does not balance")
	}
}

func TestStockOnlyFallsBetweenFills(t *testing.T) {
	f := example(t)
	r := rand.New(rand.NewSource(8))
	for i := 0; i < 20; i++ {
		on := randomDay(r)
		points, err := stock.Forecast(f, on, 3)
		if err != nil {
			t.Fatal(err)
		}
		for j := 1; j < len(points); j++ {
			if points[j].Casks == points[j-1].Casks && points[j].Volume > points[j-1].Volume+1e-6 {
				t.Fatalf("from %v the stock grew with no new cask", on)
			}
			if points[j].Lost < -1e-6 {
				t.Fatalf("from %v the angels gave spirit back", on)
			}
		}
	}
}

func TestSoleraBooksBalance(t *testing.T) {
	r := rand.New(rand.NewSource(9))
	for i := 0; i < 30; i++ {
		s := solera.System{Scales: 1 + r.Intn(5), Volume: 1000 + r.Float64()*20000, Share: 0.05 + r.Float64()*0.4,
			PerYear: 1 + r.Intn(4), Loss: r.Float64() * 0.06}
		sacas, err := solera.Run(s, 1+r.Intn(60))
		if err != nil {
			t.Fatal(err)
		}
		for _, sc := range sacas {
			for _, row := range sc.Rows {
				if math.Abs(row.Volume()-s.Volume) > 1e-6*s.Volume {
					t.Fatalf("%+v: a row is not full after saca %d", s, sc.Number)
				}
			}
			// the solera loses to the air before the draw, so it never yields more than its share
			if sc.Drawn > s.Volume*s.Share+1e-9 {
				t.Fatalf("%+v: drew %v at saca %d", s, sc.Drawn, sc.Number)
			}
		}
	}
}
