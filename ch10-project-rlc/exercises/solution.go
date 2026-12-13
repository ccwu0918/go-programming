//go:build solution

package exercises

import (
	"errors"
	"math"
	"math/cmplx"
)

// NewCircuit 建立電路。
func NewCircuit(r, l, c float64) (*Circuit, error) {
	if r < 0 {
		return nil, errors.New("電阻不可為負")
	}
	if l <= 0 || c <= 0 {
		return nil, errors.New("電感與電容必須大於 0")
	}
	return &Circuit{R: r, L: l, C: c}, nil
}

// Impedance 回傳總阻抗。
func (c *Circuit) Impedance(f float64) complex128 {
	w := 2 * math.Pi * f
	return complex(c.R, w*c.L-1/(w*c.C))
}

// ResonantFreq 回傳諧振頻率。
func (c *Circuit) ResonantFreq() float64 {
	return 1 / (2 * math.Pi * math.Sqrt(c.L*c.C))
}

// QFactor 回傳品質因數。
func (c *Circuit) QFactor() float64 { return math.Sqrt(c.L/c.C) / c.R }

// Current 回傳複數電流。
func (c *Circuit) Current(v, f float64) complex128 {
	return complex(v, 0) / c.Impedance(f)
}

// Sweep 以對數刻度掃描頻率。
func (c *Circuit) Sweep(v, fStart, fStop float64, n int) []Point {
	pts := make([]Point, n)
	ratio := math.Pow(fStop/fStart, 1/float64(n-1))
	f := fStart
	for k := range pts {
		pts[k] = Point{Freq: f, IMag: cmplx.Abs(c.Current(v, f))}
		f *= ratio
	}
	return pts
}
