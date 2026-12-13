// 用 uint8 模擬 8 個 LED 的 GPIO 輸出暫存器，練習位元運算。
package main

import "fmt"

func main() {
	var portB uint8 // 零值 0：8 顆 LED 全暗

	// 逐一點亮 LED0 ~ LED7（OR 設定位元）
	for n := range 8 { // Go 1.22：range 一個整數，等同 for n := 0; n < 8; n++
		portB |= 1 << n
		fmt.Printf("點亮 LED%d → %08b\n", n, portB)
	}

	// 反轉偶數位元（XOR）
	portB ^= 0b01010101
	fmt.Printf("反轉偶數位 → %08b\n", portB)

	// 清除高 4 位（AND NOT，C 要寫 portB & ~0xF0）
	portB &^= 0xF0
	fmt.Printf("清除高 4 位 → %08b\n", portB)

	// 讀取 LED3 的狀態（AND）
	on := portB&(1<<3) != 0
	fmt.Println("LED3 亮著嗎？", on)

	// 全部反相：C 用 ~，Go 用 ^
	fmt.Printf("全部反相 → %08b\n", ^portB)
}
