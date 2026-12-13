// Package rlc 分析串聯 RLC 電路的交流響應。
package rlc

import (
	"errors"
	"math"
	"math/cmplx"
)

// Circuit 是一個串聯 RLC 電路。
type Circuit struct {
	R float64 // 電阻 Ω
	L float64 // 電感 H
	C float64 // 電容 F
}

// New 建立電路；R 不可為負，L、C 必須大於 0。
func New(r, l, c float64) (*Circuit, error) {
	if r < 0 {
		return nil, errors.New("電阻不可為負")
	}
	if l <= 0 || c <= 0 {
		return nil, errors.New("電感與電容必須大於 0")
	}
	return &Circuit{R: r, L: l, C: c}, nil
}

// Impedance 回傳頻率 f 下的總阻抗 Z = R + j(ωL − 1/(ωC))。
func (c *Circuit) Impedance(f float64) complex128 {
	w := 2 * math.Pi * f
	return complex(c.R, w*c.L-1/(w*c.C))
}

// ResonantFreq 回傳諧振頻率 f0 = 1/(2π√(LC))。
func (c *Circuit) ResonantFreq() float64 {
	return 1 / (2 * math.Pi * math.Sqrt(c.L*c.C))
}

// QFactor 回傳品質因數 Q = (1/R)√(L/C)；R 為 0 時回傳 +Inf。
func (c *Circuit) QFactor() float64 {
	return math.Sqrt(c.L/c.C) / c.R
}

// Current 回傳電源振幅 v、頻率 f 時的電流（複數）。
func (c *Circuit) Current(v, f float64) complex128 {
	return complex(v, 0) / c.Impedance(f)
}

// Point 是頻率掃描的一個點。
type Point struct {
	Freq     float64 // Hz
	ZMag     float64 // |Z| Ω
	IMag     float64 // |I| A
	PhaseDeg float64 // 電流相角（度）
}

// Sweep 在 fStart~fStop 之間以對數刻度取 n 點（n >= 2）。
func (c *Circuit) Sweep(v, fStart, fStop float64, n int) []Point {
	pts := make([]Point, n)
	ratio := math.Pow(fStop/fStart, 1/float64(n-1))
	f := fStart
	for k := range pts {
		z := c.Impedance(f)
		i := c.Current(v, f)
		pts[k] = Point{
			Freq:     f,
			ZMag:     cmplx.Abs(z),
			IMag:     cmplx.Abs(i),
			PhaseDeg: cmplx.Phase(i) * 180 / math.Pi,
		}
		f *= ratio
	}
	return pts
}
