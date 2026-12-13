// 交換變數、傳值與傳指標的差別。
package main

import "fmt"

func swap(a, b *int) {
	*a, *b = *b, *a // Go 可以同時指定多個值，不需要暫存變數
}

func calibrateCopy(v float64) { v += 0.1 }  // 改到的是複本
func calibrate(v *float64)    { *v += 0.1 } // 改到原本的變數

func doubleAll(vs []float64) { // 切片的元素會被改到
	for i := range vs {
		vs[i] *= 2
	}
}

func main() {
	x, y := 3, 7
	swap(&x, &y)
	fmt.Println("交換後：x =", x, "y =", y)

	// 其實 Go 交換兩個變數只要一行
	x, y = y, x
	fmt.Println("再交換：x =", x, "y =", y)

	reading := 3.2
	calibrateCopy(reading)
	fmt.Printf("傳值後：%.1f\n", reading)
	calibrate(&reading)
	fmt.Printf("傳指標後：%.1f\n", reading)

	samples := []float64{1, 2, 3}
	doubleAll(samples)
	fmt.Println("切片元素被修改：", samples)

	// 陣列則是整個複製
	arr := [3]float64{1, 2, 3}
	copyArr := arr
	copyArr[0] = 100
	fmt.Println("陣列沒被修改：", arr)

	p := &reading
	fmt.Printf("p 的型態 %T，指向的值 %.1f，位址 %p\n", p, *p, p)
}
