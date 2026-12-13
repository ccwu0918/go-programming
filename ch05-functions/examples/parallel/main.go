// 並聯電阻：用可變參數取代 C++ 的函式多載。
package main

import "fmt"

// parallel 計算任意個電阻並聯後的等效電阻。
// C++ 可能要寫 parallel(r1, r2)、parallel(r1, r2, r3) 好幾個版本。
func parallel(rs ...float64) float64 {
	sum := 0.0
	for _, r := range rs {
		sum += 1 / r
	}
	return 1 / sum
}

// series 計算串聯
func series(rs ...float64) float64 {
	total := 0.0
	for _, r := range rs {
		total += r
	}
	return total
}

// Go 沒有預設參數：用兩個名字不同的函式表達「有沒有給導線電阻」
func wireLoss(i float64) float64         { return wireLossWithR(i, 0.5) }
func wireLossWithR(i, r float64) float64 { return i * i * r }

func main() {
	fmt.Println("100Ω // 100Ω =", parallel(100, 100), "Ω")
	fmt.Println("1k // 2k // 2k =", parallel(1e3, 2e3, 2e3), "Ω")

	// 把切片展開傳入
	bank := []float64{330, 330, 330, 330}
	fmt.Printf("四顆 330Ω 並聯 = %.1f Ω\n", parallel(bank...))

	// 函式可以當參數傳遞
	combine := func(name string, f func(...float64) float64) {
		fmt.Printf("%s(220, 470) = %.1f Ω\n", name, f(220, 470))
	}
	combine("series", series)
	combine("parallel", parallel)

	fmt.Printf("10 A 流過預設 0.5 Ω 導線，損耗 %.1f W\n", wireLoss(10))
	fmt.Printf("10 A 流過 0.1 Ω 導線，損耗 %.1f W\n", wireLossWithR(10, 0.1))
}
