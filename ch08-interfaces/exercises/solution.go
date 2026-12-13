//go:build solution

package exercises

import "math"

// Impedance 回傳電阻的阻抗。
func (r Resistor) Impedance(freq float64) complex128 { return complex(r.R, 0) }

// Name 回傳 "R"。
func (r Resistor) Name() string { return "R" }

// Impedance 回傳電感的阻抗。
func (l Inductor) Impedance(freq float64) complex128 {
	return complex(0, 2*math.Pi*freq*l.L)
}

// Name 回傳 "L"。
func (l Inductor) Name() string { return "L" }

// Impedance 回傳電容的阻抗。
func (c Capacitor) Impedance(freq float64) complex128 {
	return complex(0, -1/(2*math.Pi*freq*c.C))
}

// Name 回傳 "C"。
func (c Capacitor) Name() string { return "C" }

// SeriesImpedance 回傳串聯總阻抗。
func SeriesImpedance(parts []Component, freq float64) complex128 {
	var total complex128
	for _, p := range parts {
		total += p.Impedance(freq)
	}
	return total
}
