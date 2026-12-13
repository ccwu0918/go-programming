// 8×8 LED 點矩陣：巢狀迴圈與標籤 break。
package main

import "fmt"

func main() {
	// 畫出一個愛心圖案，每一列用 uint8 的 8 個位元表示
	heart := [8]uint8{
		0b00000000,
		0b01100110,
		0b11111111,
		0b11111111,
		0b01111110,
		0b00111100,
		0b00011000,
		0b00000000,
	}
	for _, row := range heart {
		for col := 7; col >= 0; col-- {
			if row&(1<<col) != 0 {
				fmt.Print("● ")
			} else {
				fmt.Print("· ")
			}
		}
		fmt.Println()
	}

	// 掃描找出第一顆亮著的 LED：找到就用標籤一次跳出兩層迴圈
	// （C 要另外設一個 found 旗標，或用 goto）
	fmt.Println()
scan:
	for r, row := range heart {
		for col := 7; col >= 0; col-- {
			if row&(1<<col) != 0 {
				fmt.Printf("第一顆亮的 LED 在第 %d 列、第 %d 行\n", r, 7-col)
				break scan
			}
		}
	}
}
