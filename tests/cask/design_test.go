package cask_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/cask"
)

func TestDesignHoldsItsVolume(t *testing.T) {
	for _, s := range cask.Shapes() {
		p := cask.Proportions{Length: 1.4, Head: 0.85, Shape: s}
		for _, v := range []float64{20, 200, 650} {
			c, err := cask.Design(v, p)
			if err != nil {
				t.Fatal(err)
			}
			near(t, c.Volume(), v, v*1e-9, s.String())
			near(t, c.Length/c.Bilge, 1.4, 1e-12, "length kept")
			near(t, c.Head/c.Bilge, 0.85, 1e-12, "head kept")
		}
	}
}

func TestLikeAStandard(t *testing.T) {
	c, err := cask.Like("barrel", 100)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := cask.Named("barrel")
	near(t, c.Volume(), 100, 1e-9, "volume")
	near(t, c.Length/c.Bilge, b.Length/b.Bilge, 1e-12, "a barrel's proportion")
	if c.Name != "100 litre barrel" {
		t.Fatalf("name %q", c.Name)
	}
	// half the volume is the cube root of a half of each measure
	near(t, c.Bilge, b.Bilge*0.7937*1.0012, 0.003, "bilge")
	if _, err := cask.Like("tun", 100); err == nil {
		t.Fatal("tun accepted")
	}
	if _, err := cask.Like("barrel", 0); err == nil {
		t.Fatal("no volume accepted")
	}
}

func TestFit(t *testing.T) {
	p := cask.Of(mustNamed(t, "hogshead"))
	c, err := cask.Fit(p, 1.0, 0.6, 0.027, 0.06)
	if err != nil {
		t.Fatal(err)
	}
	if c.Length+0.12 > 1.0+1e-9 || c.Bilge+0.054 > 0.6+1e-9 {
		t.Fatalf("does not fit: %+v", c)
	}
	if c.Length+0.12 < 1.0-1e-9 && c.Bilge+0.054 < 0.6-1e-9 {
		t.Fatal("the largest cask touches one side of the space")
	}
	if _, err := cask.Fit(p, 0.1, 0.1, 0.027, 0.06); err == nil || !strings.Contains(err.Error(), "fits") {
		t.Fatalf("got %v", err)
	}
	if _, err := cask.Fit(p, 0, 1, 0.02, 0.02); err == nil {
		t.Fatal("no space accepted")
	}
}

func TestProportionsValidate(t *testing.T) {
	for _, p := range []cask.Proportions{{Length: 0.3, Head: 0.8}, {Length: 1.4, Head: 0.5}, {Length: 1.4, Head: 1.2}} {
		if _, err := cask.Design(100, p); err == nil {
			t.Fatalf("%+v accepted", p)
		}
		if _, err := cask.Fit(p, 1, 1, 0.02, 0.02); err == nil {
			t.Fatalf("%+v accepted", p)
		}
	}
}

func mustNamed(t *testing.T, name string) cask.Cask {
	t.Helper()
	e, err := cask.Named(name)
	if err != nil {
		t.Fatal(err)
	}
	return e.Cask
}
