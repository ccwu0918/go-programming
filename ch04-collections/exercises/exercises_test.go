package exercises

import (
	"maps"
	"math"
	"testing"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestStats(t *testing.T) {
	avg, vpp, rms := Stats([]float64{1, -1, 1, -1})
	if !near(avg, 0) || !near(vpp, 2) || !near(rms, 1) {
		t.Errorf("Stats([1 -1 1 -1]) = (%v, %v, %v)，應該是 (0, 2, 1)", avg, vpp, rms)
	}
	avg, vpp, rms = Stats([]float64{3, 4})
	if !near(avg, 3.5) || !near(vpp, 1) || !near(rms, math.Sqrt(12.5)) {
		t.Errorf("Stats([3 4]) = (%v, %v, %v)，應該是 (3.5, 1, %v)", avg, vpp, rms, math.Sqrt(12.5))
	}
	avg, vpp, rms = Stats(nil)
	if avg != 0 || vpp != 0 || rms != 0 {
		t.Errorf("Stats(nil) = (%v, %v, %v)，應該是 (0, 0, 0)", avg, vpp, rms)
	}
}

func TestPeakHour(t *testing.T) {
	var kwh [24]float64
	kwh[19] = 2.8
	kwh[20] = 2.8
	kwh[7] = 1.5
	if got := PeakHour(kwh); got != 19 {
		t.Errorf("PeakHour = %d，應該是 19（同為最大時取最早的時段）", got)
	}
	var flat [24]float64
	if got := PeakHour(flat); got != 0 {
		t.Errorf("全部為 0 時 PeakHour = %d，應該是 0", got)
	}
}

func TestCountParts(t *testing.T) {
	cases := []struct {
		bom  string
		want map[string]int
	}{
		{"R1, R2,C1 , LED1", map[string]int{"R": 2, "C": 1, "LED": 1}},
		{"U1,U2,U10,J1", map[string]int{"U": 3, "J": 1}},
		{"", map[string]int{}},
	}
	for _, c := range cases {
		got := CountParts(c.bom)
		if got == nil {
			t.Errorf("CountParts(%q) 回傳 nil，應該回傳 map", c.bom)
			continue
		}
		if !maps.Equal(got, c.want) {
			t.Errorf("CountParts(%q) = %v，應該是 %v", c.bom, got, c.want)
		}
	}
}
