//go:build solution

package exercises

// Current 用歐姆定律計算電流 I = V / R。
func Current(v, r float64) float64 { return v / r }

// SetBit 把第 n 個位元設為 1。
func SetBit(reg uint8, n uint) uint8 { return reg | 1<<n }

// ClearBit 把第 n 個位元清為 0。
func ClearBit(reg uint8, n uint) uint8 { return reg &^ (1 << n) }

// TestBit 回傳第 n 個位元是否為 1。
func TestBit(reg uint8, n uint) bool { return reg&(1<<n) != 0 }
