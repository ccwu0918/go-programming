package exercises

import (
	"math"
	"testing"
	"time"
)

func TestParallelRMS(t *testing.T) {
	channels := [][]float64{
		{1, -1, 1, -1},
		{3, 4},
		{},
		{2, 2, 2},
	}
	want := []float64{1, math.Sqrt(12.5), 0, 2}
	got := ParallelRMS(channels)
	if len(got) != len(want) {
		t.Fatalf("ParallelRMS 回傳 %d 個結果，應該是 %d 個", len(got), len(want))
	}
	for i := range want {
		if math.Abs(got[i]-want[i]) > 1e-9 {
			t.Errorf("通道 %d 的 RMS = %v，應該是 %v", i, got[i], want[i])
		}
	}
	if got := ParallelRMS(nil); got == nil || len(got) != 0 {
		t.Errorf("ParallelRMS(nil) = %v，應該回傳長度 0 的切片", got)
	}
}

func TestSumChannel(t *testing.T) {
	in := make(chan float64)
	go func() {
		for _, v := range []float64{1.5, 2.5, 3} {
			in <- v
		}
		close(in)
	}()

	done := make(chan float64)
	go func() { done <- SumChannel(in) }()

	select {
	case got := <-done:
		if got != 7 {
			t.Errorf("SumChannel = %v，應該是 7", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("SumChannel 超過 2 秒沒有回傳，是不是沒有在 channel 關閉時結束？")
	}
}
