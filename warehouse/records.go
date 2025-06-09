package warehouse

import (
	"errors"
	"fmt"
)

// records reads what has been done to the cask since it was filled: where it lies, its
// gauges, the samples drawn and the moves made, each list in date order.
func (rc rawCask) records(c *Cask) error {
	var err error
	if rc.At != nil {
		if c.At, err = rc.At.convert(); err != nil {
			return err
		}
	}
	for i, rg := range rc.Gauges {
		g, err := rg.convert(*c)
		if err != nil {
			return fmt.Errorf("gauge %d: %w", i+1, err)
		}
		if n := len(c.Gauges); n > 0 && !g.Date.After(c.Gauges[n-1].Date) {
			return fmt.Errorf("gauge %d on %s is not after the one before it", i+1, g.Date.Format(DateLayout))
		}
		c.Gauges = append(c.Gauges, g)
	}
	for i, rs := range rc.Samples {
		s, err := rs.convert(*c)
		if err != nil {
			return fmt.Errorf("sample %d: %w", i+1, err)
		}
		if n := len(c.Samples); n > 0 && s.Date.Before(c.Samples[n-1].Date) {
			return fmt.Errorf("sample %d on %s is before the one listed above it", i+1, s.Date.Format(DateLayout))
		}
		c.Samples = append(c.Samples, s)
	}
	for i, rm := range rc.Moves {
		m, err := rm.convert(*c)
		if err != nil {
			return fmt.Errorf("move %d: %w", i+1, err)
		}
		if n := len(c.Moves); n > 0 && !m.Date.After(c.Moves[n-1].Date) {
			return fmt.Errorf("move %d on %s is not after the one before it", i+1, m.Date.Format(DateLayout))
		}
		c.Moves = append(c.Moves, m)
	}
	if len(c.Moves) > 0 && !c.At.Placed() {
		return errors.New("a cask that has been moved needs the place it lies now")
	}
	return nil
}
