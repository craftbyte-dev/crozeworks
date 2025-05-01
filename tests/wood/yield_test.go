package wood_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/wood"
)

var (
	log   = wood.Log{Diameter: 0.6, Length: 4, Sapwood: 0.03, Core: 0.04}
	blank = wood.Blank{Width: 0.09, Thickness: 0.032, Length: 0.95}
)

func TestSawnBeatsRived(t *testing.T) {
	sawn, err := wood.Mill(log, blank, wood.Sawn)
	if err != nil {
		t.Fatal(err)
	}
	rived, err := wood.Mill(log, blank, wood.Rived)
	if err != nil {
		t.Fatal(err)
	}
	if sawn.Bolts != 4 || rived.Bolts != 4 {
		t.Fatalf("a four metre log makes four bolts: %d %d", sawn.Bolts, rived.Bolts)
	}
	if sawn.Blanks <= rived.Blanks {
		t.Fatalf("sawing yields more: %d against %d", sawn.Blanks, rived.Blanks)
	}
	// mill rules put quarter sawn yield near half the log and split near a fifth
	if sawn.Share < 0.3 || sawn.Share > 0.55 || rived.Share < 0.12 || rived.Share > 0.3 {
		t.Fatalf("shares %v sawn, %v rived", sawn.Share, rived.Share)
	}
	if sawn.Heart >= sawn.LogCubic || sawn.Heart <= 0 {
		t.Fatal("heartwood volume")
	}
	if sawn.Blanks != sawn.Bolts*sawn.PerBolt {
		t.Fatal("blanks")
	}
	if c := sawn.Casks(40); c < float64(sawn.Blanks)/40-1e-9 || c > float64(sawn.Blanks)/40+1e-9 {
		t.Fatal("casks")
	}
	if sawn.Casks(0) != 0 {
		t.Fatal("no staves a cask")
	}
	if wood.Sawn.String() != "sawn" || wood.Rived.String() != "rived" {
		t.Fatal("names")
	}
}

func TestBiggerLogsGiveMoreThanInProportion(t *testing.T) {
	small, _ := wood.Mill(log, blank, wood.Rived)
	big := log
	big.Diameter = 0.9
	large, _ := wood.Mill(big, blank, wood.Rived)
	if large.Share <= small.Share {
		t.Fatalf("a bigger log loses less to its sapwood and core: %v against %v", large.Share, small.Share)
	}
}

func TestMillRefusesNonsense(t *testing.T) {
	cases := []struct {
		l    wood.Log
		b    wood.Blank
		m    wood.Method
		want string
	}{
		{wood.Log{Diameter: 0.1, Length: 4}, blank, wood.Sawn, "not a stave log"},
		{wood.Log{Diameter: 0.6}, blank, wood.Sawn, "needs a length"},
		{wood.Log{Diameter: 0.6, Length: 4, Sapwood: -1}, blank, wood.Sawn, "negative"},
		{log, wood.Blank{Width: 0.09}, wood.Sawn, "needs a width"},
		{log, blank, wood.Method(9), "unknown method"},
		{wood.Log{Diameter: 0.25, Length: 4, Sapwood: 0.03, Core: 0.04}, blank, wood.Sawn, "too narrow"},
		{wood.Log{Diameter: 0.6, Length: 0.5, Sapwood: 0.03}, blank, wood.Sawn, "shorter than"},
	}
	for _, c := range cases {
		if _, err := wood.Mill(c.l, c.b, c.m); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%+v: got %v", c, err)
		}
	}
}
