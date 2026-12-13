package exercises

import (
	"math"
	"math/cmplx"
	"testing"
)

func nearC(a, b complex128) bool { return cmplx.Abs(a-b) < 1e-6 }

func TestImpedance(t *testing.T) {
	f := 1000.0
	w := 2 * math.Pi * f
	cases := []struct {
		c    Component
		want complex128
		name string
	}{
		{Resistor{100}, complex(100, 0), "R"},
		{Inductor{10e-3}, complex(0, w*10e-3), "L"},
		{Capacitor{1e-6}, complex(0, -1/(w*1e-6)), "C"},
	}
	for _, c := range cases {
		if got := c.c.Impedance(f); !nearC(got, c.want) {
			t.Errorf("%T.Impedance(%v) = %v，應該是 %v", c.c, f, got, c.want)
		}
		if got := c.c.Name(); got != c.name {
			t.Errorf("%T.Name() = %q，應該是 %q", c.c, got, c.name)
		}
	}
}

func TestSeriesImpedance(t *testing.T) {
	// 選 L、C 使 1 kHz 時諧振：XL == XC，總阻抗只剩電阻
	l := 10e-3
	c := 1 / (math.Pow(2*math.Pi*1000, 2) * l)
	parts := []Component{Resistor{50}, Inductor{l}, Capacitor{c}}
	if got := SeriesImpedance(parts, 1000); !nearC(got, 50) {
		t.Errorf("諧振時串聯阻抗 = %v，應該是 50+0j", got)
	}
	if got := SeriesImpedance(nil, 1000); got != 0 {
		t.Errorf("沒有元件時應該回傳 0，實際 %v", got)
	}
	two := []Component{Resistor{100}, Resistor{220}}
	if got := SeriesImpedance(two, 60); !nearC(got, 320) {
		t.Errorf("兩顆電阻串聯 = %v，應該是 320", got)
	}
}
