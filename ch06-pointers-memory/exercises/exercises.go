//go:build !solution

// Package exercises 是第 6 章的練習題。
// 完成函式後執行：go test ./ch06-pointers-memory/...
package exercises

// Swap 交換 *a 與 *b 的值。
func Swap(a, b *int) {
	// TODO
}

// Calibrate 把 *v 加上 offset。v 是 nil 時什麼都不做（不可以 panic）。
func Calibrate(v *float64, offset float64) {
	// TODO
}

// CalibrateAll 把切片裡的每一個值都加上 offset，直接修改原切片，不回傳。
func CalibrateAll(vs []float64, offset float64) {
	// TODO
}

// Larger 回傳指向 a、b 中較大值的指標（相等時回傳 a）。
// 提示：回傳的是參數本身，不是新的變數。
func Larger(a, b *float64) *float64 {
	// TODO
	return nil
}
