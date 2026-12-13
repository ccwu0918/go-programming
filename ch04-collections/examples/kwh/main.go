// 一天 24 小時的用電量：固定大小的陣列。
package main

import "fmt"

func main() {
	// 陣列大小是型態的一部分：[24]float64 和 [12]float64 是不同型態
	kwh := [24]float64{
		0.3, 0.3, 0.2, 0.2, 0.2, 0.3, 0.8, 1.5,
		1.2, 0.9, 0.8, 0.9, 1.3, 1.0, 0.9, 0.9,
		1.1, 1.6, 2.4, 2.8, 2.5, 1.9, 1.1, 0.6,
	}

	total, peak := 0.0, 0
	for h, e := range kwh {
		total += e
		if e > kwh[peak] {
			peak = h
		}
	}
	fmt.Printf("全天用電 %.1f 度，尖峰在 %02d:00（%.1f 度）\n", total, peak, kwh[peak])

	// 長條圖
	for h, e := range kwh {
		bar := ""
		for range int(e * 10) {
			bar += "█"
		}
		fmt.Printf("%02d | %s %.1f\n", h, bar, e)
	}

	// 陣列指定是「整個複製」：改 backup 不會影響 kwh
	backup := kwh
	backup[0] = 99
	fmt.Println("kwh[0] =", kwh[0], "，backup[0] =", backup[0])

	// 執行期越界會 panic（把下一行的註解拿掉試試看）
	// h := 24; fmt.Println(kwh[h])
}
