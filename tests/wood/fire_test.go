package wood_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/crozeworks/wood"
)

func TestFiresRunLightToHeavy(t *testing.T) {
	list := wood.Fires()
	if list[0].Name != "none" || list[len(list)-1].Name != "char 4" {
		t.Fatalf("order %v", list)
	}
	var lastToast, lastChar wood.Fire
	for _, f := range list[1:] {
		prev := &lastToast
		if f.Char {
			prev = &lastChar
		}
		if prev.Name != "" {
			if f.Seconds <= prev.Seconds || f.Depth <= prev.Depth || f.Effect.Colour <= prev.Effect.Colour {
				t.Fatalf("%s is not heavier than %s", f.Name, prev.Name)
			}
			if f.Effect.Tannin >= prev.Effect.Tannin {
				t.Fatalf("%s should cook off more tannin than %s", f.Name, prev.Name)
			}
		}
		*prev = f
	}
}

func TestOnlyCharFilters(t *testing.T) {
	for _, f := range wood.Fires() {
		if (f.Effect.Filter > 0) != f.Char {
			t.Fatalf("%s: filter %v", f.Name, f.Effect.Filter)
		}
	}
}

func TestVanillinPeaksAtMediumPlus(t *testing.T) {
	m, _ := wood.FireNamed("m")
	mp, _ := wood.FireNamed("m+")
	h, _ := wood.FireNamed("h")
	if !(mp.Effect.Vanillin > m.Effect.Vanillin && mp.Effect.Vanillin > h.Effect.Vanillin) {
		t.Fatal("heavy toast burns vanillin away again")
	}
	if h.Effect.Lactone >= m.Effect.Lactone {
		t.Fatal("heat cooks lactone off")
	}
}

func TestFireNamed(t *testing.T) {
	cases := map[string]string{"#4": "char 4", "Alligator": "char 4", "medium  plus": "medium plus",
		"": "none", "CHAR3": "char 3", "raw": "none", "light": "light"}
	for in, want := range cases {
		f, err := wood.FireNamed(in)
		if err != nil || f.Name != want {
			t.Fatalf("%q: %v %v", in, f.Name, err)
		}
	}
	if _, err := wood.FireNamed("well done"); err == nil {
		t.Fatal("well done accepted")
	}
}

func TestParseFinish(t *testing.T) {
	f, err := wood.ParseFinish("medium plus, char 2")
	if err != nil {
		t.Fatal(err)
	}
	if f.String() != "medium plus toast, char 2" {
		t.Fatalf("got %q", f)
	}
	e := f.Effect()
	mp, _ := wood.FireNamed("medium plus")
	c2, _ := wood.FireNamed("char 2")
	near(t, e.Vanillin, mp.Effect.Vanillin+0.6*(c2.Effect.Vanillin-1), 1e-12, "vanillin")
	near(t, e.Tannin, mp.Effect.Tannin*c2.Effect.Tannin, 1e-12, "tannin")
	near(t, e.Filter, c2.Effect.Filter, 0, "filter")
	near(t, e.Smoke, c2.Effect.Smoke, 0, "smoke")
	for text, want := range map[string]string{"char 3": "char 3", "light": "light toast", "none": "raw", "": "raw"} {
		f, err := wood.ParseFinish(text)
		if err != nil || f.String() != want {
			t.Fatalf("%q: %q %v", text, f, err)
		}
	}
	raw, _ := wood.ParseFinish("")
	if raw.Effect() != (wood.Effect{Vanillin: 1, Lactone: 1, Tannin: 1, Colour: 1, Sweet: 1}) {
		t.Fatalf("raw effect %+v", raw.Effect())
	}
}

func TestParseFinishRefusesDoubles(t *testing.T) {
	for _, text := range []string{"char 1, char 4", "light, heavy", "medium, burnt"} {
		_, err := wood.ParseFinish(text)
		if err == nil {
			t.Fatalf("%q accepted", text)
		}
	}
	_, err := wood.ParseFinish("light, heavy")
	if !strings.Contains(err.Error(), "two toasts") {
		t.Fatalf("got %v", err)
	}
}
