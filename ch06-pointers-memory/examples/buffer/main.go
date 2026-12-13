// 執行時才決定大小的取樣緩衝區；回傳區域變數的指標；nil 指標的 panic。
package main

import (
	"fmt"
	"math"
)

// newBuffer 取代 C 的 malloc：大小在執行時才決定，用完不必 free。
func newBuffer(n int) []float64 {
	return make([]float64, n)
}

// newReading 回傳區域變數的位址 —— 在 C 是懸空指標，在 Go 完全合法。
func newReading(v float64) *float64 {
	r := v
	return &r
}

type Sensor struct {
	Name   string
	Offset float64
}

func main() {
	for _, n := range []int{4, 8} {
		buf := newBuffer(n)
		for i := range buf {
			buf[i] = math.Round(math.Sin(float64(i))*1000) / 1000
		}
		fmt.Printf("緩衝區 %d 點：%v\n", n, buf)
	}

	p := newReading(4.98)
	fmt.Println("透過指標讀到：", *p)

	// 指向 struct 的指標，欄位一樣用 . 存取（C 要用 ->）
	s := &Sensor{Name: "溫度"}
	s.Offset = -0.3
	fmt.Printf("%+v\n", *s)

	// new(T) 配置一個零值並回傳指標
	q := new(Sensor)
	fmt.Printf("new 出來的零值：%+v\n", *q)

	// 對 nil 指標解參考會 panic，並告訴你是哪一行；用 recover 示範攔下來
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("攔到 panic：", r)
		}
	}()
	var missing *Sensor // 零值是 nil
	fmt.Println(missing.Name)
}
