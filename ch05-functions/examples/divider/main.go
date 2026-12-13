// 分壓電路：用多回傳值與 error 取代 C 的「錯誤碼＋輸出指標參數」。
package main

import (
	"errors"
	"fmt"
)

// divider 回傳分壓輸出 Vout = Vin · R2 / (R1 + R2)。
func divider(vin, r1, r2 float64) (float64, error) {
	if r1 < 0 || r2 < 0 {
		return 0, errors.New("電阻不能是負的")
	}
	if r1+r2 == 0 {
		return 0, errors.New("電阻總和不能是 0")
	}
	return vin * r2 / (r1 + r2), nil
}

// 具名回傳值：回傳值也可以取名字，函式開頭就宣告好
func currentAndPower(v, r float64) (i, p float64) {
	i = v / r
	p = v * i
	return // 直接 return 會回傳 i 和 p
}

func main() {
	cases := [][3]float64{
		{5, 10e3, 10e3},
		{12, 9.1e3, 3.3e3},
		{3.3, 0, 0},
		{5, -1, 100},
	}
	for _, c := range cases {
		vout, err := divider(c[0], c[1], c[2])
		if err != nil {
			fmt.Printf("Vin=%v R1=%v R2=%v → 錯誤：%v\n", c[0], c[1], c[2], err)
			continue
		}
		fmt.Printf("Vin=%v R1=%v R2=%v → Vout = %.3f V\n", c[0], c[1], c[2], vout)
	}

	i, p := currentAndPower(12, 470)
	fmt.Printf("12 V 接 470 Ω：I = %.2f mA，P = %.3f W\n", i*1000, p)
}
