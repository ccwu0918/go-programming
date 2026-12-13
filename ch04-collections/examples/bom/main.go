// 解析 BOM 表（Bill of Materials）的元件標記：字串處理、map 與排序。
package main

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

func main() {
	bom := "R1, R2, C1, U1, R3, C2, D1, LED1, R4, U2, J1"

	count := map[string]int{}
	for _, ref := range strings.Split(bom, ",") {
		ref = strings.TrimSpace(ref)
		// 取出開頭的英文字母當作元件類別，例如 "LED1" → "LED"
		kind := strings.TrimRightFunc(ref, unicode.IsDigit)
		count[kind]++
	}

	// map 的走訪順序是隨機的，先把鍵排序再印
	kinds := make([]string, 0, len(count))
	for k := range count {
		kinds = append(kinds, k)
	}
	slices.Sort(kinds)

	names := map[string]string{"C": "電容", "D": "二極體", "J": "連接器", "LED": "發光二極體", "R": "電阻", "U": "IC"}
	for _, k := range kinds {
		name, ok := names[k]
		if !ok {
			name = "未知"
		}
		fmt.Printf("%-4s %-6s × %d\n", k, name, count[k])
	}

	// UTF-8：len 是位元組數，range 一次取一個字元
	label := "R1=4.7kΩ"
	fmt.Printf("\n%q 有 %d 個位元組、%d 個字元\n", label, len(label), len([]rune(label)))
	for i, r := range label {
		fmt.Printf("[%d]%c ", i, r)
	}
	fmt.Println()
}
