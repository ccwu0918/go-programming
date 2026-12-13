//go:build solution

package exercises

// Swap 交換 *a 與 *b 的值。
func Swap(a, b *int) { *a, *b = *b, *a }

// Calibrate 把 *v 加上 offset；v 為 nil 時不做事。
func Calibrate(v *float64, offset float64) {
	if v == nil {
		return
	}
	*v += offset
}

// CalibrateAll 把切片裡的每一個值都加上 offset。
func CalibrateAll(vs []float64, offset float64) {
	for i := range vs {
		vs[i] += offset
	}
}

// Larger 回傳指向較大值的指標。
func Larger(a, b *float64) *float64 {
	if *b > *a {
		return b
	}
	return a
}
