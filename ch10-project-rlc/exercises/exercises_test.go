package exercises

import (
	"math"
	"math/cmplx"
	"testing"
)

func near(a, b, tol float64) bool { return math.Abs(a-b) <= tol*math.Max(1, math.Abs(b)) }

func circuit(t *testing.T) *Circuit {
	t.Helper()
	c, err := NewCircuit(10, 10e-3, 1e-6)
	if err != nil || c == nil {
		t.Fatalf("NewCircuit(10, 10m, 1µ) = (%v, %v)，應該成功", c, err)
	}
	return c
}

func TestNewCircuit(t *testing.T) {
	circuit(t)
	for _, bad := range [][3]float64{{-1, 1, 1}, {1, 0, 1}, {1, 1, 0}, {1, -1, 1}} {
		if c, err := NewCircuit(bad[0], bad[1], bad[2]); err == nil || c != nil {
			t.Errorf("NewCircuit(%v) 應該回傳 (nil, error)", bad)
		}
	}
}

func TestResonance(t *testing.T) {
	c := circuit(t)
	f0 := c.ResonantFreq()
	if want := 1591.549430918953; !near(f0, want, 1e-9) {
		t.Errorf("ResonantFreq = %v，應該是 %v", f0, want)
	}
	if z := c.Impedance(f0); !near(real(z), 10, 1e-9) || math.Abs(imag(z)) > 1e-6 {
		t.Errorf("諧振時 Impedance = %v，應該是 10+0j", z)
	}
	if q := c.QFactor(); !near(q, 10, 1e-9) {
		t.Errorf("QFactor = %v，應該是 10", q)
	}
	if i := c.Current(10, f0); !near(cmplx.Abs(i), 1, 1e-9) {
		t.Errorf("諧振時 |Current(10V)| = %v，應該是 1 A", cmplx.Abs(i))
	}
}

func TestImpedanceOffResonance(t *testing.T) {
	c := circuit(t)
	z := c.Impedance(1000)
	w := 2 * math.Pi * 1000
	want := complex(10, w*10e-3-1/(w*1e-6))
	if cmplx.Abs(z-want) > 1e-9 {
		t.Errorf("Impedance(1000) = %v，應該是 %v", z, want)
	}
	if imag(c.Impedance(100)) >= 0 {
		t.Error("低於諧振頻率時應該呈電容性（虛部為負）")
	}
	if imag(c.Impedance(10000)) <= 0 {
		t.Error("高於諧振頻率時應該呈電感性（虛部為正）")
	}
}

func TestSweep(t *testing.T) {
	c := circuit(t)
	pts := c.Sweep(10, 10, 1000, 3)
	if len(pts) != 3 {
		t.Fatalf("Sweep 回傳 %d 點，應該是 3 點", len(pts))
	}
	for k, want := range []float64{10, 100, 1000} {
		if !near(pts[k].Freq, want, 1e-9) {
			t.Errorf("第 %d 點頻率 = %v，應該是 %v", k, pts[k].Freq, want)
		}
		if wantI := cmplx.Abs(c.Current(10, want)); !near(pts[k].IMag, wantI, 1e-9) {
			t.Errorf("第 %d 點電流 = %v，應該是 %v", k, pts[k].IMag, wantI)
		}
	}
	// 掃描範圍包含諧振頻率時，最大電流應該出現在 f0 附近
	f0 := c.ResonantFreq()
	wide := c.Sweep(10, f0/10, f0*10, 41)
	best := 0
	for k, p := range wide {
		if p.IMag > wide[best].IMag {
			best = k
		}
	}
	if !near(wide[best].Freq, f0, 1e-6) {
		t.Errorf("最大電流出現在 %v Hz，應該在諧振頻率 %v Hz", wide[best].Freq, f0)
	}
}
