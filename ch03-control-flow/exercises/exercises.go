//go:build !solution

// Package exercises 是第 3 章的練習題。
// 完成函式後執行：go test ./ch03-control-flow/...
package exercises

// BatteryLevel 依單顆鋰電池電壓 v 回傳狀態：
//
//	v >= 4.0         → "滿電"
//	3.7 <= v < 4.0   → "正常"
//	3.4 <= v < 3.7   → "偏低"
//	v < 3.4          → "請充電"
func BatteryLevel(v float64) string {
	// TODO
	return ""
}

// ColorDigit 把電阻色碼的顏色轉成數字：
// 黑 0、棕 1、紅 2、橙 3、黃 4、綠 5、藍 6、紫 7、灰 8、白 9。
// 不認識的顏色回傳 -1。提示：用 switch。
func ColorDigit(color string) int {
	// TODO
	return 0
}

// IsLeapYear 判斷西元 year 是否為閏年：
// 能被 4 整除但不能被 100 整除，或能被 400 整除。
func IsLeapYear(year int) bool {
	// TODO
	return false
}

// TimeConstantsTo 回傳 RC 充電時，電容電壓至少要經過幾個「整數個」時間常數 τ，
// 才會達到電源電壓的 percent%（0 < percent < 100）。
// 經過 n 個 τ 後的比例為 1 − e^(−n)，例如：
//
//	TimeConstantsTo(63) == 1   （1 − e^−1 ≈ 63.2%）
//	TimeConstantsTo(99) == 5   （1 − e^−5 ≈ 99.3%）
//
// 提示：用 for 迴圈從 n = 1 開始試，math.Exp 計算 e 的次方。
func TimeConstantsTo(percent float64) int {
	// TODO
	return 0
}
