package exercises

import (
	"math"
	"slices"
	"testing"
)

func TestSwap(t *testing.T) {
	a, b := 3, 7
	Swap(&a, &b)
	if a != 7 || b != 3 {
		t.Errorf("Swap 後 a=%d b=%d，應該是 a=7 b=3", a, b)
	}
}

func TestCalibrate(t *testing.T) {
	v := 3.2
	Calibrate(&v, 0.1)
	if math.Abs(v-3.3) > 1e-9 {
		t.Errorf("Calibrate 後 v = %v，應該是 3.3", v)
	}
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Calibrate(nil, ...) 不應該 panic：%v", r)
		}
	}()
	Calibrate(nil, 1)
}

func TestCalibrateAll(t *testing.T) {
	vs := []float64{1, 2, 3}
	CalibrateAll(vs, -0.5)
	if want := []float64{0.5, 1.5, 2.5}; !slices.Equal(vs, want) {
		t.Errorf("CalibrateAll 後 = %v，應該是 %v", vs, want)
	}
}

func TestLarger(t *testing.T) {
	a, b := 3.3, 5.0
	if Larger(&a, &b) == nil {
		t.Fatal("Larger 回傳 nil")
	}
	if p := Larger(&a, &b); p != &b {
		t.Errorf("Larger(&3.3, &5.0) 應該回傳 &b")
	}
	if p := Larger(&b, &a); p != &b {
		t.Errorf("Larger(&5.0, &3.3) 應該回傳第一個參數")
	}
	c, d := 1.0, 1.0
	if p := Larger(&c, &d); p != &c {
		t.Errorf("相等時應該回傳第一個參數")
	}
	// 透過回傳的指標修改，原變數要跟著改
	*Larger(&a, &b) = 0
	if b != 0 {
		t.Errorf("透過 Larger 回傳的指標修改後 b = %v，應該是 0", b)
	}
}
