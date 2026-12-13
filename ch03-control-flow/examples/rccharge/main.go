// RC 電路充電模擬：Go 沒有 while，用 for 加條件代替。
//
// 電容電壓 Vc(t) = Vs·(1 − e^(−t/RC))，這裡用小步長數值模擬。
package main

import "fmt"

func main() {
	const (
		vs  = 5.0    // 電源電壓 V
		r   = 10e3   // 10 kΩ
		c   = 100e-6 // 100 µF
		dt  = 1e-3   // 每步 1 ms
		tau = r * c  // 時間常數 1 s
	)

	vc, t := 0.0, 0.0
	nextReport := 0.0

	// 相當於 C 的 while (vc < 0.99 * vs)
	for vc < 0.99*vs {
		i := (vs - vc) / r // 充電電流
		vc += i / c * dt   // dV = I/C · dt
		t += dt

		if t >= nextReport {
			fmt.Printf("t = %.1f τ\tVc = %.3f V\n", t/tau, vc)
			nextReport += tau / 2
		}
	}
	fmt.Printf("充到 99%% 共花 %.2f 秒（約 %.1f τ）\n", t, t/tau)

	// do-while 的寫法：先做一次，再判斷
	attempts := 0
	for {
		attempts++
		fmt.Println("開機自我檢測，第", attempts, "次")
		if attempts >= 3 { // 條件不成立時跳出
			break
		}
	}
}
