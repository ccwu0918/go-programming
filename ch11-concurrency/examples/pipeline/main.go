// 取樣 → 濾波 → 告警 的三段管線：用 channel 串接 goroutine，用 select 處理逾時。
package main

import (
	"fmt"
	"math/rand"
	"time"
)

// sampler 每 5 ms 產生一筆帶雜訊的溫度讀值，送完 n 筆後關閉 channel。
func sampler(n int) <-chan float64 {
	out := make(chan float64)
	go func() {
		defer close(out)
		temp := 25.0
		for i := range n {
			if i > 20 {
				temp += 0.8 // 第 20 筆之後開始過熱
			}
			out <- temp + rand.NormFloat64()*0.5
			time.Sleep(5 * time.Millisecond)
		}
	}()
	return out
}

// movingAverage 對輸入做 4 點移動平均（簡單的低通濾波）。
func movingAverage(in <-chan float64) <-chan float64 {
	out := make(chan float64)
	go func() {
		defer close(out)
		var window []float64
		for v := range in {
			window = append(window, v)
			if len(window) > 4 {
				window = window[1:]
			}
			sum := 0.0
			for _, w := range window {
				sum += w
			}
			out <- sum / float64(len(window))
		}
	}()
	return out
}

func main() {
	const limit = 35.0
	filtered := movingAverage(sampler(40))
	timeout := time.After(2 * time.Second)

	count := 0
	for {
		select { // 同時等待多個 channel，誰先有資料就處理誰
		case v, ok := <-filtered:
			if !ok {
				fmt.Println("取樣結束，共", count, "筆，沒有觸發告警")
				return
			}
			count++
			if v > limit {
				fmt.Printf("⚠️ 第 %d 筆濾波後溫度 %.1f °C 超過 %.0f °C，切斷電源！\n", count, v, limit)
				return
			}
			if count%5 == 0 {
				fmt.Printf("第 %2d 筆：%.1f °C\n", count, v)
			}
		case <-timeout:
			fmt.Println("逾時：感測器沒有回應")
			return
		}
	}
}
