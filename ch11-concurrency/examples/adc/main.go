// 4 個 ADC 通道同時取樣並計算 RMS：goroutine 與 sync.WaitGroup。
package main

import (
	"fmt"
	"math"
	"sync"
	"time"
)

// sample 模擬一個通道取樣 n 點（每點花一點時間，模擬硬體轉換時間）。
func sample(ch, n int) []float64 {
	freq := float64(ch + 1)
	amp := 1.0 + 0.5*float64(ch)
	data := make([]float64, n)
	for i := range data {
		data[i] = amp * math.Sin(2*math.Pi*freq*float64(i)/float64(n))
		time.Sleep(50 * time.Microsecond)
	}
	return data
}

func rms(xs []float64) float64 {
	sum := 0.0
	for _, x := range xs {
		sum += x * x
	}
	return math.Sqrt(sum / float64(len(xs)))
}

func main() {
	const channels, points = 4, 400

	// 依序取樣
	start := time.Now()
	for ch := range channels {
		_ = rms(sample(ch, points))
	}
	serial := time.Since(start)

	// 同時取樣：每個通道一個 goroutine，各自寫進 results[ch]，不會互相干擾
	results := make([]float64, channels)
	var wg sync.WaitGroup
	start = time.Now()
	for ch := range channels {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[ch] = rms(sample(ch, points))
		}()
	}
	wg.Wait()
	parallel := time.Since(start)

	for ch, v := range results {
		fmt.Printf("通道 %d：RMS = %.3f（理論值 %.3f）\n", ch, v, (1.0+0.5*float64(ch))/math.Sqrt2)
	}
	fmt.Printf("依序取樣 %v，同時取樣 %v\n", serial.Round(time.Millisecond), parallel.Round(time.Millisecond))
}
