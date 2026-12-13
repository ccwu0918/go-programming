//go:build !solution

// Package exercises 是第 1 章的練習題。
// 完成函式後執行：go test ./ch01-types-operators/...
package exercises

// Current 用歐姆定律計算電流 I = V / R（單位：安培）。
func Current(v, r float64) float64 {
	// TODO
	return 0
}

// SetBit 把暫存器 reg 的第 n 個位元設為 1，回傳新的值。
// 例如 SetBit(0b0000_0001, 3) == 0b0000_1001。
func SetBit(reg uint8, n uint) uint8 {
	// TODO
	return 0
}

// ClearBit 把暫存器 reg 的第 n 個位元清為 0，回傳新的值。
// 提示：Go 有 &^ 運算子。
func ClearBit(reg uint8, n uint) uint8 {
	// TODO
	return 0
}

// TestBit 回傳暫存器 reg 的第 n 個位元是否為 1。
func TestBit(reg uint8, n uint) bool {
	// TODO
	return false
}
