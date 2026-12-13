// Package exercises 是第 7 章的練習題。
// 完成 exercises.go 裡的方法後執行：go test ./ch07-structs-methods/...
package exercises

// Motor 是馬達控制器，欄位已經定義好，不要修改。
type Motor struct {
	name    string
	rpm     int
	maxRPM  int
	running bool
}
