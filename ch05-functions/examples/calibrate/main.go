// 感測器校正：閉包（closure）會記住建立時的參數；defer 保證收尾一定執行。
package main

import "fmt"

// newCalibrator 回傳一個「已經設定好增益與偏移」的校正函式。
func newCalibrator(gain, offset float64) func(float64) float64 {
	return func(raw float64) float64 {
		return raw*gain + offset
	}
}

// newCounter 示範閉包可以保存狀態：每呼叫一次，計數加 1
func newCounter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

func measure(name string, cal func(float64) float64, raws []float64) {
	fmt.Println("▶ 開啟", name, "電源")
	defer fmt.Println("■ 關閉", name, "電源") // 不論怎麼離開函式，最後都會執行

	for _, raw := range raws {
		if raw < 0 {
			fmt.Println("  讀到負值，提早結束")
			return // 提早 return，defer 仍然會執行
		}
		fmt.Printf("  原始 %.3f → 校正後 %.3f\n", raw, cal(raw))
	}
}

func main() {
	ch1 := newCalibrator(1.02, -0.05)
	ch2 := newCalibrator(0.98, 0.10)

	measure("通道 1", ch1, []float64{1.0, 2.5, 3.3})
	measure("通道 2", ch2, []float64{0.5, -1, 4.0})

	next := newCounter()
	next()
	next()
	fmt.Println("第", next(), "次取樣")
}
