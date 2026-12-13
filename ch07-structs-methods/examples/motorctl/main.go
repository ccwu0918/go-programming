// 從另一個套件使用 motor：只看得到大寫開頭的函式與方法。
package main

import (
	"fmt"

	"github.com/ccwu0918/go-programming/ch07-structs-methods/motor"
)

func main() {
	spindle := motor.New("主軸", 3000)
	fan := motor.New("散熱風扇", 1200)
	fmt.Println("建立了", motor.Count(), "台馬達")

	// 還沒啟動就設定轉速
	if err := spindle.SetRPM(1500); err != nil {
		fmt.Println("錯誤：", err)
	}

	spindle.Start()
	for _, r := range []int{1500, 2800, 3500} {
		if err := spindle.SetRPM(r); err != nil {
			fmt.Println("錯誤：", err)
			continue
		}
		fmt.Println(spindle) // 會自動呼叫 String()
	}

	fan.Start()
	_ = fan.SetRPM(900)
	fmt.Println(fan)

	spindle.Stop()
	fmt.Println(spindle, "，目前轉速", spindle.RPM())

	// 下面這行無法編譯：rpm 是小寫，motor 套件以外看不到
	// spindle.rpm = 99999
}
