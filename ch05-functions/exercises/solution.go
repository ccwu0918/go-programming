//go:build solution

package exercises

import "errors"

// Divider 回傳分壓電路的輸出電壓。
func Divider(vin, r1, r2 float64) (float64, error) {
	if r1 < 0 || r2 < 0 {
		return 0, errors.New("電阻不能是負的")
	}
	if r1+r2 == 0 {
		return 0, errors.New("電阻總和不能是 0")
	}
	return vin * r2 / (r1 + r2), nil
}

// Parallel 回傳任意個電阻並聯的等效電阻。
func Parallel(rs ...float64) (float64, error) {
	if len(rs) == 0 {
		return 0, errors.New("至少要一個電阻")
	}
	sum := 0.0
	for _, r := range rs {
		if r <= 0 {
			return 0, errors.New("電阻必須大於 0")
		}
		sum += 1 / r
	}
	return 1 / sum, nil
}

// NewCalibrator 回傳一個校正函式。
func NewCalibrator(gain, offset float64) func(float64) float64 {
	return func(raw float64) float64 { return raw*gain + offset }
}
