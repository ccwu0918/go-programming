//go:build !solution

package exercises

// 阻抗公式（ω = 2πf，math.Pi 是 π，complex(實部, 虛部) 建立複數）：
//
//	電阻 Z = R
//	電感 Z = jωL
//	電容 Z = 1 / (jωC) = −j / (ωC)

// Impedance 回傳電阻的阻抗。
func (r Resistor) Impedance(freq float64) complex128 {
	// TODO
	return 0
}

// Name 回傳 "R"。
func (r Resistor) Name() string { return "" } // TODO

// Impedance 回傳電感的阻抗。
func (l Inductor) Impedance(freq float64) complex128 {
	// TODO
	return 0
}

// Name 回傳 "L"。
func (l Inductor) Name() string { return "" } // TODO

// Impedance 回傳電容的阻抗。
func (c Capacitor) Impedance(freq float64) complex128 {
	// TODO
	return 0
}

// Name 回傳 "C"。
func (c Capacitor) Name() string { return "" } // TODO

// SeriesImpedance 回傳所有元件串聯在頻率 freq 下的總阻抗（各阻抗相加）。
// 沒有元件時回傳 0。
func SeriesImpedance(parts []Component, freq float64) complex128 {
	// TODO
	return 0
}
