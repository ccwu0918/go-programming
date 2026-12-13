//go:build !solution

package exercises

import "io"

// WriteLog 把紀錄以 CSV 格式寫到 w。第一行是表頭 second,volt,amp，
// 之後每筆一行；秒數是整數，電壓與電流固定 3 位小數。例如：
//
//	second,volt,amp
//	0,12.000,1.500
//	1,11.950,1.520
//
// 提示：encoding/csv 的 NewWriter、Write、Flush、Error；strconv.FormatFloat(x, 'f', 3, 64)。
func WriteLog(w io.Writer, recs []Record) error {
	// TODO
	return nil
}

// ReadLog 從 r 讀取 WriteLog 產生的 CSV（第一行是表頭，要跳過）。
//   - 欄位數不對或數字解析失敗：回傳 (nil, 非 nil 的 error)
//   - 電壓 < 0 或 > MaxVolt：回傳 (nil, *RangeError)，Line 是該筆資料的行號
//   - 只有表頭沒有資料：回傳空切片與 nil
//
// 提示：csv.NewReader(r).ReadAll()；strconv.Atoi、strconv.ParseFloat。
func ReadLog(r io.Reader) ([]Record, error) {
	// TODO
	return nil, nil
}
