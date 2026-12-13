// 歐姆定律、功率與分貝：練習 float64、明確轉型與 math 套件。
package main

import (
	"fmt"
	"math"
)

func main() {
	const supply = 12.0 // 無型態常數，用在 float64 運算裡就是 float64
	resistance := 470.0 // Ω，型態推斷為 float64
	milliamps := 25     // mA，型態推斷為 int

	current := supply / resistance // A
	fmt.Printf("電流 I = V/R = %.4f A\n", current)

	// int 不能直接跟 float64 運算，必須明確轉型
	amps := float64(milliamps) / 1000
	power := amps * amps * resistance
	fmt.Printf("%d mA 流過 %.0f Ω 的功率 = %.3f W\n", milliamps, resistance, power)

	// 整數除法陷阱
	fmt.Println("整數除法 250/1000 =", 250/1000)
	fmt.Println("浮點除法 250.0/1000 =", 250.0/1000)

	// 電壓增益換算分貝：20·log10(Vout/Vin)
	vin, vout := 0.1, 2.5
	fmt.Printf("增益 = %.2f dB\n", 20*math.Log10(vout/vin))

	// 弦波有效值：Vrms = Vp / √2
	vp := 155.0
	fmt.Printf("峰值 %.0f V 的有效值 = %.1f V\n", vp, vp/math.Sqrt2)

	fmt.Println("較大的電阻：", max(470, 1000, 220), "Ω")
}
