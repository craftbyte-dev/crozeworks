package stock

import (
	"fmt"
	"time"

	"github.com/craftbyte-dev/crozeworks/warehouse"
)

// Amount is a quantity of spirit in litres and litres of pure alcohol.
type Amount struct {
	Litres, Alcohol float64
}

func (a Amount) add(b Amount) Amount { return Amount{a.Litres + b.Litres, a.Alcohol + b.Alcohol} }
func (a Amount) sub(b Amount) Amount { return Amount{a.Litres - b.Litres, a.Alcohol - b.Alcohol} }

// Book is a warehouse's stock account for a period, as a bonded warehouse keeps it: what
// was held at the start, what came in, what went out, and what was held at the end. The
// losses are what is left to balance the account: what the angels took, and whatever a
// leaking cask lost besides.
type Book struct {
	From, To time.Time
	Opening  Amount
	Receipts Amount // casks filled in the period
	Samples  Amount // drawn from casks in the period
	Losses   Amount
	Closing  Amount
	Lines    []Line
}

// Line is one cask's part of the book.
type Line struct {
	Cask                                     string
	Opening, Receipt, Samples, Loss, Closing Amount
}

// Account draws up the stock book for a period. Every cask is estimated at both ends, so
// a gauge taken in the period sets the closing figure and its difference from the model
// shows in the losses.
func Account(f warehouse.File, from, to time.Time) (Book, error) {
	if !to.After(from) {
		return Book{}, fmt.Errorf("the period must end after it starts")
	}
	b := Book{From: from, To: to}
	for _, c := range f.Casks {
		if c.Filled.After(to) {
			continue
		}
		var l Line
		l.Cask = c.ID
		if c.Filled.After(from) {
			l.Receipt = Amount{c.Volume, c.Volume * c.Strength}
		} else {
			e, err := Of(f, c, from)
			if err != nil {
				return Book{}, err
			}
			l.Opening = Amount{e.Volume, e.Alcohol()}
		}
		for _, s := range c.Samples {
			if s.Date.After(from) && !s.Date.After(to) {
				e, err := Of(f, c, s.Date)
				if err != nil {
					return Book{}, err
				}
				l.Samples = l.Samples.add(Amount{s.Volume, s.Volume * e.Strength})
			}
		}
		e, err := Of(f, c, to)
		if err != nil {
			return Book{}, err
		}
		l.Closing = Amount{e.Volume, e.Alcohol()}
		l.Loss = l.Opening.add(l.Receipt).sub(l.Samples).sub(l.Closing)
		b.Opening = b.Opening.add(l.Opening)
		b.Receipts = b.Receipts.add(l.Receipt)
		b.Samples = b.Samples.add(l.Samples)
		b.Losses = b.Losses.add(l.Loss)
		b.Closing = b.Closing.add(l.Closing)
		b.Lines = append(b.Lines, l)
	}
	return b, nil
}

// LossRate is the losses as a share of the alcohol held, a year.
func (b Book) LossRate() float64 {
	years := b.To.Sub(b.From).Hours() / 24 / 365.25
	held := (b.Opening.Alcohol + b.Closing.Alcohol) / 2
	if held == 0 || years == 0 {
		return 0
	}
	return b.Losses.Alcohol / held / years
}
