// 歐姆定律計算機：從標準輸入讀電壓與電阻，示範 fmt.Scan 與錯誤處理。
//
//	echo "12 470" | go run ./ch02-input-output/examples/ohmcalc
package main

import (
	"fmt"
	"os"
)

func main() {
	var v, r float64
	fmt.Print("請輸入電壓(V) 與電阻(Ω)，以空白分隔：")

	if _, err := fmt.Scan(&v, &r); err != nil {
		fmt.Println("\n輸入格式錯誤：", err)
		os.Exit(1) // 以非 0 結束碼離開，等同 C 的 return 1
	}
	if r <= 0 {
		fmt.Println("\n電阻必須大於 0")
		os.Exit(1)
	}

	i := v / r
	fmt.Printf("\nI = %.4f A = %.2f mA\n", i, i*1000)
	fmt.Printf("P = %.4f W\n", v*i)
}
