//go:build solution

package exercises

import (
	"errors"
	"fmt"
)

// FormatReading 回傳「名稱: 數值 單位」，數值固定兩位小數。
func FormatReading(name string, value float64, unit string) string {
	return fmt.Sprintf("%s: %.2f %s", name, value, unit)
}

// ParseVR 從一行文字解析出電壓與電阻。
func ParseVR(line string) (v, r float64, err error) {
	if _, err = fmt.Sscan(line, &v, &r); err != nil {
		return 0, 0, fmt.Errorf("需要兩個數字：%w", err)
	}
	if r <= 0 {
		return 0, 0, errors.New("電阻必須大於 0")
	}
	return v, r, nil
}
