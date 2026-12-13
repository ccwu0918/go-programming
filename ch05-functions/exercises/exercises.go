//go:build !solution

// Package exercises 是第 5 章的練習題。
// 完成函式後執行：go test ./ch05-functions/...
package exercises

// Divider 回傳分壓電路的輸出電壓 Vout = Vin · R2 / (R1 + R2)。
// R1 或 R2 小於 0，或 R1 + R2 等於 0 時，回傳 (0, 非 nil 的 error)。
func Divider(vin, r1, r2 float64) (float64, error) {
	// TODO
	return 0, nil
}

// Parallel 回傳任意個電阻並聯的等效電阻。
// 沒有傳入任何電阻，或任一電阻小於等於 0 時，回傳 (0, 非 nil 的 error)。
// 例如 Parallel(100, 100) == (50, nil)。
func Parallel(rs ...float64) (float64, error) {
	// TODO
	return 0, nil
}

// NewCalibrator 回傳一個校正函式 f，使得 f(raw) == raw*gain + offset。
func NewCalibrator(gain, offset float64) func(float64) float64 {
	// TODO
	return nil
}
