// R、L、C 在交流電路中的阻抗：用介面做多型，取代 C++ 的抽象類別與 virtual。
package main

import (
	"fmt"
	"math"
	"math/cmplx"
)

// Component 是所有被動元件的共同介面。
type Component interface {
	Impedance(freq float64) complex128
}

type Resistor struct{ R float64 }  // Ω
type Inductor struct{ L float64 }  // H
type Capacitor struct{ C float64 } // F

func (r Resistor) Impedance(f float64) complex128 { return complex(r.R, 0) }
func (l Inductor) Impedance(f float64) complex128 { return complex(0, 2*math.Pi*f*l.L) }
func (c Capacitor) Impedance(f float64) complex128 {
	return complex(0, -1/(2*math.Pi*f*c.C))
}

// String 讓元件印出來好看（實作 fmt.Stringer 介面）
func (r Resistor) String() string  { return fmt.Sprintf("R=%gΩ", r.R) }
func (l Inductor) String() string  { return fmt.Sprintf("L=%gH", l.L) }
func (c Capacitor) String() string { return fmt.Sprintf("C=%gF", c.C) }

func describe(c Component) string {
	switch v := c.(type) { // type switch：依實際型態分流
	case Resistor:
		return "電阻，與頻率無關"
	case Inductor:
		return fmt.Sprintf("電感，頻率越高阻抗越大（%gH）", v.L)
	case Capacitor:
		return fmt.Sprintf("電容，頻率越高阻抗越小（%gF）", v.C)
	default:
		return "未知元件"
	}
}

func main() {
	parts := []Component{Resistor{100}, Inductor{10e-3}, Capacitor{1e-6}}

	for _, f := range []float64{60, 1e3, 10e3} {
		fmt.Printf("── f = %g Hz ──\n", f)
		var total complex128
		for _, p := range parts {
			z := p.Impedance(f) // 多型：同一個呼叫，不同的行為
			total += z
			fmt.Printf("  %-10v Z = %8.2f %+9.2fj Ω\n", p, real(z), imag(z))
		}
		mag, phase := cmplx.Polar(total)
		fmt.Printf("  串聯總阻抗 |Z| = %.2f Ω，相角 %.1f°\n", mag, phase*180/math.Pi)
	}

	fmt.Println()
	for _, p := range parts {
		fmt.Println(p, "→", describe(p))
	}

	// 型態斷言：確認某個介面值是不是特定型態
	if c, ok := parts[2].(Capacitor); ok {
		fmt.Printf("第 3 個元件是電容，容值 %g F\n", c.C)
	}
}
