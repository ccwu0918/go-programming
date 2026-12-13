//go:build solution

package exercises

import (
	"math"
	"strings"
	"unicode"
)

// Stats 回傳平均、峰對峰值與有效值。
func Stats(samples []float64) (avg, vpp, rms float64) {
	if len(samples) == 0 {
		return 0, 0, 0
	}
	lo, hi := samples[0], samples[0]
	sum, sumSq := 0.0, 0.0
	for _, v := range samples {
		sum += v
		sumSq += v * v
		lo, hi = min(lo, v), max(hi, v)
	}
	n := float64(len(samples))
	return sum / n, hi - lo, math.Sqrt(sumSq / n)
}

// PeakHour 回傳用電最多的時段。
func PeakHour(kwh [24]float64) int {
	peak := 0
	for h, e := range kwh {
		if e > kwh[peak] {
			peak = h
		}
	}
	return peak
}

// CountParts 統計 BOM 字串中各類元件的數量。
func CountParts(bom string) map[string]int {
	count := map[string]int{}
	for _, ref := range strings.Split(bom, ",") {
		ref = strings.TrimSpace(ref)
		if ref == "" {
			continue
		}
		count[strings.TrimRightFunc(ref, unicode.IsDigit)]++
	}
	return count
}
