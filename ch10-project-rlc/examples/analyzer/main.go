// 串聯 RLC 電路分析器：命令列參數、套件匯入、複數運算、頻率掃描與 CSV 輸出。
//
//	go run ./ch10-project-rlc/examples/analyzer -r 10 -l 0.01 -c 1e-6 -csv sweep.csv
package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/ccwu0918/go-programming/ch10-project-rlc/rlc"
)

func main() {
	// flag 套件取代 C 手動解析 argc/argv
	r := flag.Float64("r", 10, "電阻 Ω")
	l := flag.Float64("l", 10e-3, "電感 H")
	c := flag.Float64("c", 1e-6, "電容 F")
	v := flag.Float64("v", 10, "電源振幅 V")
	points := flag.Int("n", 41, "掃描點數")
	csvPath := flag.String("csv", "", "輸出頻率掃描的 CSV 檔名（留空則不輸出）")
	flag.Parse()

	circuit, err := rlc.New(*r, *l, *c)
	if err != nil {
		fmt.Fprintln(os.Stderr, "參數錯誤：", err)
		os.Exit(1)
	}

	f0 := circuit.ResonantFreq()
	q := circuit.QFactor()
	fmt.Printf("電路：R=%g Ω  L=%g H  C=%g F  電源 %g V\n", *r, *l, *c, *v)
	fmt.Printf("諧振頻率 f0 = %.1f Hz，Q = %.2f，頻寬 = %.1f Hz\n", f0, q, f0/q)
	fmt.Printf("諧振時電流 = %.3f A（只受 R 限制）\n\n", math.Abs(real(circuit.Current(*v, f0))))

	pts := circuit.Sweep(*v, f0/10, f0*10, *points)
	peak := 0.0
	for _, p := range pts {
		peak = max(peak, p.IMag)
	}

	fmt.Printf("%10s %10s %9s %8s  電流響應\n", "f(Hz)", "|Z|(Ω)", "|I|(A)", "相角°")
	for k, p := range pts {
		if k%2 != 0 { // 螢幕上隔點顯示，CSV 才輸出全部
			continue
		}
		bar := strings.Repeat("█", int(p.IMag/peak*40))
		fmt.Printf("%10.1f %10.2f %9.4f %8.1f  %s\n", p.Freq, p.ZMag, p.IMag, p.PhaseDeg, bar)
	}

	if *csvPath != "" {
		if err := saveCSV(*csvPath, pts); err != nil {
			fmt.Fprintln(os.Stderr, "寫入 CSV 失敗：", err)
			os.Exit(1)
		}
		fmt.Println("\n已輸出", len(pts), "點到", *csvPath)
	}
}

func saveCSV(path string, pts []rlc.Point) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	_ = w.Write([]string{"freq_hz", "z_ohm", "i_amp", "phase_deg"})
	for _, p := range pts {
		_ = w.Write([]string{
			strconv.FormatFloat(p.Freq, 'f', 3, 64),
			strconv.FormatFloat(p.ZMag, 'f', 4, 64),
			strconv.FormatFloat(p.IMag, 'f', 6, 64),
			strconv.FormatFloat(p.PhaseDeg, 'f', 2, 64),
		})
	}
	w.Flush()
	return w.Error()
}
