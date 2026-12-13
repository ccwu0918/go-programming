// 取樣訊號分析：用切片（slice）收集資料，計算平均、峰對峰值與 RMS。
package main

import (
	"fmt"
	"math"
)

func main() {
	const (
		amp    = 2.5  // 振幅 V
		offset = 1.65 // 直流偏壓 V
		n      = 64   // 取樣點數
	)

	var samples []float64 // nil 切片，長度 0，可以直接 append
	for i := range n {
		v := offset + amp*math.Sin(2*math.Pi*float64(i)/n)
		samples = append(samples, v) // 一定要接住 append 的回傳值
	}
	fmt.Println("取樣點數：", len(samples), "，容量：", cap(samples))

	sum, sumSq := 0.0, 0.0
	lo, hi := samples[0], samples[0]
	for _, v := range samples {
		sum += v
		sumSq += v * v
		lo = min(lo, v)
		hi = max(hi, v)
	}
	fmt.Printf("平均（直流分量）= %.3f V\n", sum/n)
	fmt.Printf("峰對峰值 Vpp     = %.3f V\n", hi-lo)
	fmt.Printf("有效值 RMS       = %.3f V\n", math.Sqrt(sumSq/n))

	// 切片的「視窗」：不複製資料
	firstQuarter := samples[:n/4]
	fmt.Printf("前 1/4 週期有 %d 點，最後一點 %.3f V\n", len(firstQuarter), firstQuarter[len(firstQuarter)-1])

	// 需要獨立的複本時用 copy 或 slices.Clone
	clean := make([]float64, len(samples))
	copy(clean, samples)
	clean[0] = -999
	fmt.Println("改複本不影響原資料：", samples[0] != clean[0])
}
