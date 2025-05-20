package climate

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Reading is one line of a warehouse logger's record.
type Reading struct {
	At       time.Time
	Temp     float64 // C
	Humidity float64 // 0 to 1
}

// Log is a logger's record, in time order.
type Log struct {
	Readings []Reading
}

// timeLayouts are the ways loggers write when a reading was taken.
var timeLayouts = []string{"2006-01-02 15:04:05", "2006-01-02 15:04", "2006-01-02T15:04:05", "2006-01-02T15:04",
	"2006-01-02"}

// ReadLog reads a logger's CSV: a header naming a time, a temperature and a humidity
// column, in any order, then a line a reading. Temperatures are Celsius unless the header
// says F; humidity is a percentage.
func ReadLog(r io.Reader) (Log, error) {
	cr := csv.NewReader(r)
	cr.TrimLeadingSpace = true
	header, err := cr.Read()
	if err == io.EOF {
		return Log{}, errors.New("the log is empty")
	}
	if err != nil {
		return Log{}, fmt.Errorf("the log's header: %v", err)
	}
	ti, te, hu := -1, -1, -1
	fahrenheit := false
	for i, h := range header {
		h = strings.ToLower(strings.TrimSpace(h))
		switch {
		case strings.HasPrefix(h, "time") || strings.HasPrefix(h, "date"):
			ti = i
		case strings.HasPrefix(h, "temp"):
			te = i
			// "temp f", "temperature (f)" or "temp °f"
			fahrenheit = strings.HasSuffix(h, " f") || strings.Contains(h, "(f)") || strings.Contains(h, "°f")
		case strings.HasPrefix(h, "hum") || h == "rh" || strings.HasPrefix(h, "rh "):
			hu = i
		}
	}
	if ti < 0 || te < 0 || hu < 0 {
		return Log{}, errors.New("the log's header needs a time, a temperature and a humidity column")
	}
	var lg Log
	line := 1
	for {
		rec, err := cr.Read()
		line++
		if err == io.EOF {
			break
		}
		if err != nil {
			return Log{}, fmt.Errorf("line %d: %v", line, err)
		}
		var rd Reading
		ok := false
		for _, layout := range timeLayouts {
			if rd.At, err = time.Parse(layout, strings.TrimSpace(rec[ti])); err == nil {
				ok = true
				break
			}
		}
		if !ok {
			return Log{}, fmt.Errorf("line %d: %q is not a time written 2024-03-01 14:00", line, rec[ti])
		}
		if rd.Temp, err = strconv.ParseFloat(strings.TrimSpace(rec[te]), 64); err != nil || math.IsNaN(rd.Temp) {
			return Log{}, fmt.Errorf("line %d: %q is not a temperature", line, rec[te])
		}
		if fahrenheit {
			rd.Temp = (rd.Temp - 32) * 5 / 9
		}
		if rd.Temp < -40 || rd.Temp > 60 {
			return Log{}, fmt.Errorf("line %d: %.1f C is not warehouse air", line, rd.Temp)
		}
		h, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(rec[hu]), "%"), 64)
		if err != nil || h < 0 || h > 100 {
			return Log{}, fmt.Errorf("line %d: %q is not a humidity from 0 to 100", line, rec[hu])
		}
		rd.Humidity = h / 100
		lg.Readings = append(lg.Readings, rd)
	}
	if len(lg.Readings) == 0 {
		return Log{}, errors.New("the log has no readings")
	}
	sort.SliceStable(lg.Readings, func(i, j int) bool { return lg.Readings[i].At.Before(lg.Readings[j].At) })
	return lg, nil
}

// Span is the first and last time in the log.
func (l Log) Span() (time.Time, time.Time) {
	return l.Readings[0].At, l.Readings[len(l.Readings)-1].At
}

// Year averages the log month by month into a climate year. Every month must have
// readings; a log of more than a year averages the same month of each year together.
func (l Log) Year(name string) (Year, error) {
	var sumT, sumH [12]float64
	var n [12]int
	for _, r := range l.Readings {
		m := int(r.At.Month()) - 1
		sumT[m] += r.Temp
		sumH[m] += r.Humidity
		n[m]++
	}
	y := Year{Name: name, Where: "a logged warehouse"}
	var missing []string
	for m := 0; m < 12; m++ {
		if n[m] == 0 {
			missing = append(missing, time.Month(m+1).String())
			continue
		}
		y.Temp[m] = sumT[m] / float64(n[m])
		y.Humidity[m] = math.Max(0.06, sumH[m]/float64(n[m]))
	}
	if len(missing) > 0 {
		return Year{}, fmt.Errorf("the log has no readings for %s", strings.Join(missing, ", "))
	}
	return y, y.Validate()
}

// Daily is the log's mean temperature and humidity on each day it covers, keyed by date.
func (l Log) Daily() map[string]Air {
	type acc struct {
		t, h float64
		n    int
	}
	days := map[string]*acc{}
	for _, r := range l.Readings {
		k := r.At.Format("2006-01-02")
		if days[k] == nil {
			days[k] = &acc{}
		}
		days[k].t += r.Temp
		days[k].h += r.Humidity
		days[k].n++
	}
	out := map[string]Air{}
	for k, a := range days {
		out[k] = Air{Temp: a.t / float64(a.n), Humidity: a.h / float64(a.n)}
	}
	return out
}
