//go:build !solution

package exercises

// NewCircuit 建立電路。R < 0，或 L、C 小於等於 0 時回傳 (nil, 非 nil 的 error)。
func NewCircuit(r, l, c float64) (*Circuit, error) {
	// TODO
	return nil, nil
}

// Impedance 回傳頻率 f 下的總阻抗 Z = R + j(ωL − 1/(ωC))，ω = 2πf。
func (c *Circuit) Impedance(f float64) complex128 {
	// TODO
	return 0
}

// ResonantFreq 回傳諧振頻率 f0 = 1 / (2π√(LC))。
func (c *Circuit) ResonantFreq() float64 {
	// TODO
	return 0
}

// QFactor 回傳品質因數 Q = (1/R)·√(L/C)。
func (c *Circuit) QFactor() float64 {
	// TODO
	return 0
}

// Current 回傳電源振幅 v、頻率 f 時的複數電流 I = V / Z。
func (c *Circuit) Current(v, f float64) complex128 {
	// TODO
	return 0
}

// Sweep 在 fStart 到 fStop 之間以「對數刻度」取 n 個點（n >= 2，包含兩端），
// 每點記錄頻率與電流大小。相鄰兩點的頻率比值相同，
// 例如 Sweep(v, 10, 1000, 3) 的頻率是 10、100、1000。
// 提示：比值 = (fStop/fStart)^(1/(n-1))；cmplx.Abs 取複數大小。
func (c *Circuit) Sweep(v, fStart, fStop float64, n int) []Point {
	// TODO
	return nil
}
