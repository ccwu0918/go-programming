// Package exercises 是第 10 章的專題練習：自己實作串聯 RLC 電路的計算。
// 完成 exercises.go 後執行：go test ./ch10-project-rlc/...
package exercises

// Circuit 是一個串聯 RLC 電路。
type Circuit struct {
	R float64 // 電阻 Ω
	L float64 // 電感 H
	C float64 // 電容 F
}

// Point 是頻率掃描的一個點。
type Point struct {
	Freq float64 // 頻率 Hz
	IMag float64 // 電流大小 |I|（A）
}
