//go:build solution

package exercises

import "math"

// BatteryLevel 依單顆鋰電池電壓回傳狀態。
func BatteryLevel(v float64) string {
	switch {
	case v >= 4.0:
		return "滿電"
	case v >= 3.7:
		return "正常"
	case v >= 3.4:
		return "偏低"
	default:
		return "請充電"
	}
}

// ColorDigit 把電阻色碼的顏色轉成數字，不認識的回傳 -1。
func ColorDigit(color string) int {
	switch color {
	case "黑":
		return 0
	case "棕":
		return 1
	case "紅":
		return 2
	case "橙":
		return 3
	case "黃":
		return 4
	case "綠":
		return 5
	case "藍":
		return 6
	case "紫":
		return 7
	case "灰":
		return 8
	case "白":
		return 9
	default:
		return -1
	}
}

// IsLeapYear 判斷閏年。
func IsLeapYear(year int) bool {
	return year%4 == 0 && year%100 != 0 || year%400 == 0
}

// TimeConstantsTo 回傳達到 percent% 所需的最少整數個時間常數。
func TimeConstantsTo(percent float64) int {
	n := 1
	for (1-math.Exp(-float64(n)))*100 < percent {
		n++
	}
	return n
}
