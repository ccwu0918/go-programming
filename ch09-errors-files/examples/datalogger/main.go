// 資料記錄器：把量測資料寫成 CSV 檔，再讀回來分析。示範 os、encoding/csv、defer 與錯誤包裝。
package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
)

type Record struct {
	Second int
	Volt   float64
	Amp    float64
}

// writeCSV 寫到任何 io.Writer：檔案、螢幕或記憶體都可以。
func writeCSV(w io.Writer, recs []Record) error {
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
	cw.Flush()        // 別忘了把緩衝區寫出去
	return cw.Error() // Flush 過程的錯誤在這裡取得
}

func readCSV(path string) ([]Record, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("開啟 %s：%w", path, err) // %w 包裝原始錯誤
	}
	defer f.Close()

	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("解析 CSV：%w", err)
	}
	var recs []Record
	for i, row := range rows[1:] { // 跳過表頭
		sec, err1 := strconv.Atoi(row[0])
		v, err2 := strconv.ParseFloat(row[1], 64)
		a, err3 := strconv.ParseFloat(row[2], 64)
		if err := errors.Join(err1, err2, err3); err != nil {
			return nil, fmt.Errorf("第 %d 行：%w", i+2, err)
		}
		recs = append(recs, Record{sec, v, a})
	}
	return recs, nil
}

func main() {
	// 模擬 10 秒的量測：12 V 電源上下浮動、負載電流緩慢上升
	var recs []Record
	for s := range 10 {
		recs = append(recs, Record{
			Second: s,
			Volt:   12 + 0.2*math.Sin(float64(s)),
			Amp:    1.0 + 0.05*float64(s),
		})
	}

	dir, err := os.MkdirTemp("", "datalogger")
	if err != nil {
		fmt.Println("建立暫存資料夾失敗：", err)
		os.Exit(1)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "log.csv")

	f, err := os.Create(path)
	if err != nil {
		fmt.Println("建立檔案失敗：", err)
		os.Exit(1)
	}
	if err := writeCSV(f, recs); err != nil {
		fmt.Println("寫入失敗：", err)
	}
	f.Close()

	// 同一個函式也能直接寫到螢幕
	fmt.Println("── CSV 內容 ──")
	_ = writeCSV(os.Stdout, recs[:3])
	fmt.Println("...")

	back, err := readCSV(path)
	if err != nil {
		fmt.Println("讀取失敗：", err)
		os.Exit(1)
	}
	energy := 0.0
	for _, r := range back {
		energy += r.Volt * r.Amp // 每筆 1 秒，功率 × 時間 = 能量
	}
	fmt.Printf("讀回 %d 筆，平均功率 %.2f W，總能量 %.1f J\n", len(back), energy/float64(len(back)), energy)

	// 讀不存在的檔案：errors.Is 可以穿過包裝判斷根本原因
	_, err = readCSV(filepath.Join(dir, "missing.csv"))
	fmt.Println("錯誤訊息：", err)
	fmt.Println("是「檔案不存在」嗎？", errors.Is(err, os.ErrNotExist))
}
