package mature

import "fmt"

// Stage is one cask in a spirit's life: the wood, the air it lies in from the day it is
// filled, and how long.
type Stage struct {
	Wood Wood
	Air  Air
	Days int
}

// Add sums what two casks gave a spirit, one after the other. Each part comes out of the
// second cask on top of what the first gave; what the first cask cleaned stays clean, and
// the second cleans a share of what is left.
func (x Extract) Add(y Extract) Extract {
	return Extract{
		Day:      x.Day + y.Day,
		Colour:   x.Colour + y.Colour,
		Vanillin: x.Vanillin + y.Vanillin,
		Lactone:  x.Lactone + y.Lactone,
		Tannin:   x.Tannin + y.Tannin,
		Sweet:    x.Sweet + y.Sweet,
		Contents: x.Contents + y.Contents,
		Cleaned:  1 - (1-x.Cleaned)*(1-y.Cleaned),
	}
}

// Finishing follows a spirit through its casks in turn, as when whisky matured in a
// bourbon hogshead is finished for a year in a sherry octave. It returns a line at the
// fill, past every interval and at the end, with each cask's gift added to the last.
func Finishing(stages []Stage, abv float64, interval float64) ([]Extract, error) {
	if len(stages) == 0 {
		return nil, fmt.Errorf("a spirit needs at least one cask")
	}
	out := []Extract{{}}
	var before Extract
	for i, st := range stages {
		if st.Days < 1 {
			return nil, fmt.Errorf("cask %d holds the spirit for no time", i+1)
		}
		lines, err := Draw(st.Wood, st.Air, abv, st.Days, interval)
		if err != nil {
			return nil, fmt.Errorf("cask %d: %w", i+1, err)
		}
		for _, l := range lines[1:] {
			out = append(out, before.Add(l))
		}
		before = out[len(out)-1]
	}
	return out, nil
}

// Shares are how much of a finished spirit's colour and each note came from each cask.
func Shares(stages []Stage, abv float64) ([]Extract, error) {
	var parts []Extract
	for i, st := range stages {
		lines, err := Draw(st.Wood, st.Air, abv, st.Days, float64(max(st.Days, 1)))
		if err != nil {
			return nil, fmt.Errorf("cask %d: %w", i+1, err)
		}
		parts = append(parts, lines[len(lines)-1])
	}
	return parts, nil
}
