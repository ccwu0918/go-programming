//go:build !solution

// Package exercises 是第 2 章的練習題。
// 完成函式後執行：go test ./ch02-input-output/...
package exercises

// FormatReading 回傳「名稱: 數值 單位」，數值固定兩位小數。
// 例如 FormatReading("電壓", 3.3, "V") == "電壓: 3.30 V"。
// 提示：fmt.Sprintf。
func FormatReading(name string, value float64, unit string) string {
	// TODO
	return ""
}

// ParseVR 從一行文字解析出電壓與電阻，例如 "12 470" → (12, 470, nil)。
// 下列情況要回傳非 nil 的 error：
//   - 讀不到兩個數字（例如 "12"、"abc 1"）
//   - 電阻小於或等於 0
//
// 提示：fmt.Sscan、errors.New。
func ParseVR(line string) (v, r float64, err error) {
	// TODO
	return 0, 0, nil
}
