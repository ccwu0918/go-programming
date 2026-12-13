package exercises

import (
	"math"
	"testing"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestDivider(t *testing.T) {
	if v, err := Divider(5, 10e3, 10e3); err != nil || !near(v, 2.5) {
		t.Errorf("Divider(5, 10k, 10k) = (%v, %v)，應該是 (2.5, nil)", v, err)
	}
	if v, err := Divider(12, 9e3, 3e3); err != nil || !near(v, 3) {
		t.Errorf("Divider(12, 9k, 3k) = (%v, %v)，應該是 (3, nil)", v, err)
	}
	for _, c := range [][3]float64{{5, 0, 0}, {5, -1, 100}, {5, 100, -1}} {
		if v, err := Divider(c[0], c[1], c[2]); err == nil || v != 0 {
			t.Errorf("Divider(%v, %v, %v) = (%v, %v)，應該回傳 (0, error)", c[0], c[1], c[2], v, err)
		}
	}
}

func TestParallel(t *testing.T) {
	cases := []struct {
		rs   []float64
		want float64
	}{
		{[]float64{100, 100}, 50},
		{[]float64{1e3, 2e3, 2e3}, 500},
		{[]float64{470}, 470},
	}
	for _, c := range cases {
		if got, err := Parallel(c.rs...); err != nil || !near(got, c.want) {
			t.Errorf("Parallel(%v) = (%v, %v)，應該是 (%v, nil)", c.rs, got, err, c.want)
		}
	}
	if _, err := Parallel(); err == nil {
		t.Error("Parallel() 沒有電阻，應該回傳 error")
	}
	if _, err := Parallel(100, 0); err == nil {
		t.Error("Parallel(100, 0) 有 0 Ω，應該回傳 error")
	}
}

func TestNewCalibrator(t *testing.T) {
	f := NewCalibrator(1.02, -0.05)
	if f == nil {
		t.Fatal("NewCalibrator 回傳 nil")
	}
	if got := f(3.3); !near(got, 3.3*1.02-0.05) {
		t.Errorf("f(3.3) = %v，應該是 %v", got, 3.3*1.02-0.05)
	}
	g := NewCalibrator(2, 1)
	if got := g(10); !near(got, 21) {
		t.Errorf("g(10) = %v，應該是 21（兩個校正函式要各自記住自己的參數）", got)
	}
	if got := f(0); !near(got, -0.05) {
		t.Errorf("f(0) = %v，應該是 -0.05", got)
	}
}
