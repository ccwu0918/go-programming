// 鋰電池電量指示燈：比較 if-else 與「沒有運算式的 switch」。
package main

import "fmt"

func main() {
	for _, v := range []float64{4.15, 3.85, 3.55, 3.2} {
		// 寫法一：if / else if / else
		var level string
		if v >= 4.0 {
			level = "滿電 ●●●●"
		} else if v >= 3.7 {
			level = "正常 ●●●○"
		} else if v >= 3.4 {
			level = "偏低 ●●○○"
		} else {
			level = "請充電 ●○○○"
		}

		// 寫法二：switch 後面不接運算式，每個 case 自己寫條件，比一長串 if 好讀
		var led string
		switch {
		case v >= 4.0:
			led = "綠燈"
		case v >= 3.4:
			led = "黃燈"
		default:
			led = "紅燈閃爍"
		}

		fmt.Printf("%.2f V → %-10s %s\n", v, level, led)
	}
}
