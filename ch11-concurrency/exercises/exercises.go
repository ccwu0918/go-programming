//go:build !solution

// Package exercises 是第 11 章的練習題。
// 完成函式後執行：go test -race ./ch11-concurrency/...
package exercises

// ParallelRMS 為 channels 中的每一個通道各開一個 goroutine 計算有效值
// RMS = √(平方和 / 點數)，並依原本的通道順序回傳結果。
// 空的通道 RMS 為 0。channels 是空的時候回傳長度 0 的切片。
// 提示：sync.WaitGroup；每個 goroutine 只寫自己那一格 results[i]，就不會有資料競爭。
func ParallelRMS(channels [][]float64) []float64 {
	// TODO
	return nil
}

// SumChannel 從 in 持續接收數值，直到 in 被關閉，回傳所有數值的總和。
// 提示：for v := range in。
func SumChannel(in <-chan float64) float64 {
	// TODO
	return 0
}
