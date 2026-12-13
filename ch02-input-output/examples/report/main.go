// 印出一張對齊的量測報表，練習 Printf 的寬度、精度與 %v。
package main

import "fmt"

func main() {
	names := []string{"VCC", "VREF", "ADC0", "ADC1"}
	volts := []float64{5.02, 2.499, 1.8731, 0.0042}

	// 寬度以「字元數」計算，中文在終端機佔兩格會對不齊，所以表頭用英文
	fmt.Printf("%-6s|%10s|%12s\n", "Node", "Volt(V)", "Sci")
	fmt.Println("------+----------+------------")
	for i, name := range names {
		fmt.Printf("%-6s|%10.3f|%12.3e\n", name, volts[i], volts[i])
	}

	// %v 可以直接印陣列、切片；%T 印型態
	fmt.Printf("\n全部電壓：%v（型態 %T）\n", volts, volts)

	// 進位轉換：C 沒有 %b
	reg := 0xA5
	fmt.Printf("暫存器 = %d = 0x%X = 0b%08b\n", reg, reg, reg)

	// Sprintf 產生字串，不用擔心 C 的 sprintf 緩衝區溢位
	label := fmt.Sprintf("%s=%.2fV", names[0], volts[0])
	fmt.Printf("標籤：%q，長度 %d 位元組\n", label, len(label))
}
