// 四環電阻色碼：switch 可以直接比對字串，而且不會穿透。
package main

import (
	"fmt"
	"math"
)

func digit(color string) int {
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
	}
	return -1 // 沒有對應的顏色
}

func main() {
	bands := [][3]string{
		{"黃", "紫", "棕"}, // 47 × 10¹ = 470 Ω
		{"棕", "黑", "紅"}, // 10 × 10² = 1 kΩ
		{"紅", "紅", "橙"}, // 22 × 10³ = 22 kΩ
		{"粉", "黑", "黑"}, // 錯誤的顏色
	}
	for _, b := range bands {
		d1, d2, mul := digit(b[0]), digit(b[1]), digit(b[2])
		if d1 < 0 || d2 < 0 || mul < 0 {
			fmt.Println(b, "→ 無法辨識的色環")
			continue
		}
		ohm := float64(d1*10+d2) * math.Pow(10, float64(mul))
		fmt.Printf("%v → %.0f Ω\n", b, ohm)
	}
}
