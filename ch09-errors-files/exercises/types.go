// Package exercises 是第 9 章的練習題。
// 完成 exercises.go 後執行：go test ./ch09-errors-files/...
package exercises

import "fmt"

// Record 是一筆量測紀錄。
type Record struct {
	Second int     // 第幾秒
	Volt   float64 // 電壓 V
	Amp    float64 // 電流 A
}

// MaxVolt 是電壓量程上限，超過（> MaxVolt）或為負值都視為超出量程。
const MaxVolt = 30.0

// RangeError 表示 CSV 中某一行的電壓超出量程。
type RangeError struct {
	Line int     // 資料在檔案中的行號（表頭是第 1 行，第一筆資料是第 2 行）
	Volt float64 // 讀到的電壓
}

func (e *RangeError) Error() string {
	return fmt.Sprintf("第 %d 行電壓 %g V 超出量程 0~%g V", e.Line, e.Volt, MaxVolt)
}
