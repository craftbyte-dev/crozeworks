package climate_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/climate"
)

// yearLog writes a year of readings, two a day, following a preset's months.
func yearLog(t *testing.T, header string, f func(c float64) float64) string {
	t.Helper()
	y, _ := climate.Named("speyside")
	var b strings.Builder
	b.WriteString(header + "\n")
	for m := 1; m <= 12; m++ {
		for d := 1; d <= 28; d += 3 {
			for _, h := range []int{6, 18} {
				fmt.Fprintf(&b, "2024-%02d-%02d %02d:00,%.2f,%.1f\n", m, d, h, f(y.Temp[m-1]), y.Humidity[m-1]*100)
			}
		}
	}
	return b.String()
}

func TestReadLogAndAverageIt(t *testing.T) {
	text := yearLog(t, "time,temperature,humidity", func(c float64) float64 { return c })
	lg, err := climate.ReadLog(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	from, to := lg.Span()
	if from.Month() != 1 || to.Month() != 12 {
		t.Fatalf("span %v to %v", from, to)
	}
	y, err := lg.Year("logged")
	if err != nil {
		t.Fatal(err)
	}
	want, _ := climate.Named("speyside")
	for m := 0; m < 12; m++ {
		near(t, y.Temp[m], want.Temp[m], 0.01, "month temperature")
		near(t, y.Humidity[m], want.Humidity[m], 0.001, "month humidity")
	}
	days := lg.Daily()
	if a, ok := days["2024-01-01"]; !ok || a.Temp != 4 {
		t.Fatalf("daily %v %v", a, ok)
	}
}

func TestReadLogInFahrenheitAndAnyOrder(t *testing.T) {
	text := "Humidity %,Date,Temp (F)\n80,2024-01-01 06:00,50\n82%,2024-01-01T18:00,41\n"
	lg, err := climate.ReadLog(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	near(t, lg.Readings[0].Temp, 10, 1e-9, "50 F")
	near(t, lg.Readings[1].Humidity, 0.82, 1e-9, "a percent sign")
	if _, err := lg.Year("short"); err == nil || !strings.Contains(err.Error(), "February") {
		t.Fatalf("got %v", err)
	}
}

func TestReadLogMistakes(t *testing.T) {
	cases := map[string]string{
		"":                                  "empty",
		"time,temp\n":                       "needs a time, a temperature and a humidity",
		"time,temp,rh\n":                    "no readings",
		"time,temp,rh\nyesterday,10,80\n":   "line 2: \"yesterday\" is not a time",
		"time,temp,rh\n2024-01-01,hot,80\n": "is not a temperature",
		"time,temp,rh\n2024-01-01,90,80\n":  "is not warehouse air",
		"time,temp,rh\n2024-01-01,9,180\n":  "humidity from 0 to 100",
		"time,temp,rh\n2024-01-01,9\n":      "line 2",
		"time,\"temp,rh\n":                  "header",
	}
	for text, want := range cases {
		_, err := climate.ReadLog(strings.NewReader(text))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%q: want %q, got %v", text, want, err)
		}
	}
}
