package head_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/head"
)

func near(t *testing.T, got, want, tol float64, what string) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("%s: got %v, want %v (within %v)", what, got, want, tol)
	}
}

func TestCrozeDividerAndTape(t *testing.T) {
	near(t, head.Croze(0.499, 0.004), 0.507, 1e-12, "croze")
	near(t, head.Divider(0.507), 0.2535, 1e-12, "divider")
	near(t, head.FromTape(math.Pi*0.507), 0.507, 1e-12, "tape")
}

func TestBoardsCoverTheHead(t *testing.T) {
	for n := 1; n <= 7; n++ {
		p, err := head.Make(0.507, 0.0275, n, 1.3)
		if err != nil {
			t.Fatal(err)
		}
		width, area := 0.0, 0.0
		for _, b := range p.Boards {
			width += b.Width
			area += b.Area
			if b.Length > p.Diameter+1e-12 || b.Length <= 0 {
				t.Fatalf("board length %v", b.Length)
			}
		}
		near(t, width, 0.507, 1e-12, "widths")
		near(t, area, math.Pi*0.2535*0.2535, 1e-9, "areas")
		if len(p.Dowels) != 2*(n-1) {
			t.Fatalf("%d boards, %d dowels", n, len(p.Dowels))
		}
	}
}

func TestBoardsAreSymmetricWithTheWidestInTheMiddle(t *testing.T) {
	p, err := head.Make(0.6, 0.03, 5, 1.5)
	if err != nil {
		t.Fatal(err)
	}
	b := p.Boards
	near(t, b[0].Width, b[4].Width, 1e-12, "outer pair")
	near(t, b[1].Area, b[3].Area, 1e-12, "inner pair")
	near(t, b[2].Width, 1.5*b[1].Width, 1e-12, "middle board")
	near(t, b[2].Length, 0.6, 1e-12, "the middle board spans the head")
	if b[0].Length >= b[1].Length {
		t.Fatal("the chime pieces are shortest")
	}
	even, _ := head.Make(0.6, 0.03, 4, 1.5)
	near(t, even.Boards[1].Width, even.Boards[2].Width, 1e-12, "middle two")
	near(t, even.Boards[1].Width, 1.5*even.Boards[0].Width, 1e-12, "middle two wider")
}

func TestDowelsSitInTheJoints(t *testing.T) {
	p, _ := head.Make(0.6, 0.03, 3, 1)
	for _, d := range p.Dowels {
		near(t, math.Abs(d.Across), 0.1, 1e-12, "joint at a third")
		if math.Hypot(d.Across, d.Along) >= 0.3 {
			t.Fatalf("dowel off the head: %+v", d)
		}
	}
}

func TestMakeRefusesNonsense(t *testing.T) {
	cases := []struct {
		d, th  float64
		n      int
		middle float64
		want   string
	}{
		{0.05, 0.02, 4, 1, "not a cask head"},
		{0.5, 0, 4, 1, "does not suit"},
		{0.5, 0.1, 4, 1, "does not suit"},
		{0.5, 0.03, 0, 1, "use 1 to 9"},
		{0.5, 0.03, 4, 0.5, "out of reason"},
	}
	for _, c := range cases {
		_, err := head.Make(c.d, c.th, c.n, c.middle)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%+v: got %v", c, err)
		}
	}
}

func TestOakAndBevel(t *testing.T) {
	p, _ := head.Make(0.5, 0.03, 4, 1)
	near(t, p.Oak(), math.Pi*0.0625*0.03, 1e-12, "oak")
	deg, err := head.Bevel(0.03, 0.006, 0.05)
	if err != nil {
		t.Fatal(err)
	}
	near(t, deg, math.Atan(0.012/0.05)*180/math.Pi, 1e-12, "bevel")
	if _, err := head.Bevel(0.03, 0.03, 0.05); err == nil {
		t.Fatal("edge as thick as the head accepted")
	}
	if _, err := head.Bevel(0.03, 0.005, 0); err == nil {
		t.Fatal("no bevel width accepted")
	}
}
