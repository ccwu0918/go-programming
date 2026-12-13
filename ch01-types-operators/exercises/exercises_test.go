package exercises

import (
	"math"
	"testing"
)

func TestCurrent(t *testing.T) {
	cases := []struct{ v, r, want float64 }{
		{12, 470, 12.0 / 470},
		{5, 1000, 0.005},
		{3.3, 330, 0.01},
	}
	for _, c := range cases {
		if got := Current(c.v, c.r); math.Abs(got-c.want) > 1e-12 {
			t.Errorf("Current(%v, %v) = %v，應該是 %v", c.v, c.r, got, c.want)
		}
	}
}

func TestSetBit(t *testing.T) {
	cases := []struct {
		reg  uint8
		n    uint
		want uint8
	}{
		{0b0000_0001, 3, 0b0000_1001},
		{0b0000_0000, 7, 0b1000_0000},
		{0b1111_1111, 0, 0b1111_1111},
	}
	for _, c := range cases {
		if got := SetBit(c.reg, c.n); got != c.want {
			t.Errorf("SetBit(%08b, %d) = %08b，應該是 %08b", c.reg, c.n, got, c.want)
		}
	}
}

func TestClearBit(t *testing.T) {
	cases := []struct {
		reg  uint8
		n    uint
		want uint8
	}{
		{0b0000_1001, 3, 0b0000_0001},
		{0b1111_1111, 7, 0b0111_1111},
		{0b0000_0000, 2, 0b0000_0000},
	}
	for _, c := range cases {
		if got := ClearBit(c.reg, c.n); got != c.want {
			t.Errorf("ClearBit(%08b, %d) = %08b，應該是 %08b", c.reg, c.n, got, c.want)
		}
	}
}

func TestTestBit(t *testing.T) {
	reg := uint8(0b1010_0101)
	want := [8]bool{true, false, true, false, false, true, false, true}
	for n := range uint(8) {
		if got := TestBit(reg, n); got != want[n] {
			t.Errorf("TestBit(%08b, %d) = %v，應該是 %v", reg, n, got, want[n])
		}
	}
}
