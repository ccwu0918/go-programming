//go:build solution

package exercises

import (
	"math"
	"sync"
)

// ParallelRMS 為每個通道各開一個 goroutine 計算 RMS。
func ParallelRMS(channels [][]float64) []float64 {
	results := make([]float64, len(channels))
	var wg sync.WaitGroup
	for i, xs := range channels {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if len(xs) == 0 {
				return
			}
			sum := 0.0
			for _, x := range xs {
				sum += x * x
			}
			results[i] = math.Sqrt(sum / float64(len(xs)))
		}()
	}
	wg.Wait()
	return results
}

// SumChannel 加總 channel 收到的所有數值。
func SumChannel(in <-chan float64) float64 {
	total := 0.0
	for v := range in {
		total += v
	}
	return total
}
