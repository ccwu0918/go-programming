// Package exercises 是第 8 章的練習題。
// 完成 exercises.go 後執行：go test ./ch08-interfaces/...
package exercises

// Component 是交流電路中的被動元件。
type Component interface {
	// Impedance 回傳在頻率 freq（Hz）下的複數阻抗（Ω）。
	Impedance(freq float64) complex128
	// Name 回傳元件的簡短描述。
	Name() string
}

// Resistor 電阻，R 單位 Ω。
type Resistor struct{ R float64 }

// Inductor 電感，L 單位 H。
type Inductor struct{ L float64 }

// Capacitor 電容，C 單位 F。
type Capacitor struct{ C float64 }

// 下面三行會在編譯時檢查三種元件是否都實作了 Component：
// 少了任何一個方法（或簽名寫錯），這裡就會編譯失敗。這是 Go 常用的小技巧。
var (
	_ Component = Resistor{}
	_ Component = Inductor{}
	_ Component = Capacitor{}
)
