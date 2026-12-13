//go:build solution

package exercises

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
)

// WriteLog 把紀錄以 CSV 格式寫到 w。
func WriteLog(w io.Writer, recs []Record) error {
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"second", "volt", "amp"}); err != nil {
		return err
	}
	for _, r := range recs {
		row := []string{
			strconv.Itoa(r.Second),
			strconv.FormatFloat(r.Volt, 'f', 3, 64),
			strconv.FormatFloat(r.Amp, 'f', 3, 64),
		}
		if err := cw.Write(row); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

// ReadLog 從 r 讀取 CSV 紀錄。
func ReadLog(r io.Reader) ([]Record, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = 3
	rows, err := cr.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("解析 CSV：%w", err)
	}
	if len(rows) == 0 {
		return nil, errors.New("缺少表頭")
	}
	recs := []Record{}
	for i, row := range rows[1:] {
		line := i + 2
		sec, err1 := strconv.Atoi(row[0])
		v, err2 := strconv.ParseFloat(row[1], 64)
		a, err3 := strconv.ParseFloat(row[2], 64)
		if err := errors.Join(err1, err2, err3); err != nil {
			return nil, fmt.Errorf("第 %d 行：%w", line, err)
		}
		if v < 0 || v > MaxVolt {
			return nil, &RangeError{Line: line, Volt: v}
		}
		recs = append(recs, Record{sec, v, a})
	}
	return recs, nil
}
