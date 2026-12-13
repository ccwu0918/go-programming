//go:build !solution

// Package exercises 是第 4 章的練習題。
// 完成函式後執行：go test ./ch04-collections/...
package exercises

// Stats 回傳取樣值的平均 avg、峰對峰值 vpp（最大減最小）與有效值 rms（平方平均再開根號）。
// samples 是空的時候三個值都回傳 0。
func Stats(samples []float64) (avg, vpp, rms float64) {
	// TODO
	return 0, 0, 0
}

// PeakHour 回傳 24 小時用電量中最大值所在的時段（0~23）。
// 若有多個時段同為最大，回傳最早的那一個。
func PeakHour(kwh [24]float64) int {
	// TODO
	return -1
}

// CountParts 統計 BOM 字串中各類元件的數量。
// 元件之間以逗號分隔，可能有多餘的空白；類別是標記開頭的英文字母（去掉尾端數字）。
// 例如 "R1, R2,C1 , LED1" → map[C:1 LED:1 R:2]。空字串回傳空的 map（不是 nil）。
// 提示：strings.Split、strings.TrimSpace、strings.TrimRightFunc、unicode.IsDigit。
func CountParts(bom string) map[string]int {
	// TODO
	return nil
}
