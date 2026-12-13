// 感測器家族：用內嵌（embedding）重用程式碼，用介面做多型。
package main

import "fmt"

// Sensor 是共用的部分：名稱與校正偏移。
type Sensor struct {
	Name   string
	Offset float64
}

func (s *Sensor) Calibrate(off float64) { s.Offset = off }
func (s *Sensor) Unit() string          { return "?" }

// Show 示範陷阱：這裡的 s 永遠是 *Sensor，所以只會呼叫到 Sensor.Unit。
func (s *Sensor) Show() string { return s.Name + " 單位：" + s.Unit() }

// TempSensor 內嵌 Sensor，自動擁有 Name、Offset、Calibrate……
type TempSensor struct {
	Sensor
	Celsius float64
}

// Unit 「遮蔽」了內嵌 Sensor 的 Unit（不是 C++ 的 override）。
func (t *TempSensor) Unit() string   { return "°C" }
func (t *TempSensor) Value() float64 { return t.Celsius + t.Offset }

// CurrentSensor 同時內嵌 Sensor，又多了自己的欄位。
type CurrentSensor struct {
	Sensor
	Amps float64
}

func (c *CurrentSensor) Unit() string   { return "A" }
func (c *CurrentSensor) Value() float64 { return c.Amps + c.Offset }

// Reader 是真正用來做多型的介面。
type Reader interface {
	Unit() string
	Value() float64
}

func report(r Reader) string { return fmt.Sprintf("%.2f %s", r.Value(), r.Unit()) }

func main() {
	t := &TempSensor{Sensor: Sensor{Name: "NTC1"}, Celsius: 25.4}
	c := &CurrentSensor{Sensor: Sensor{Name: "ACS712"}, Amps: 1.27}

	t.Calibrate(-0.4) // 呼叫內嵌 Sensor 的方法
	c.Calibrate(0.03)
	fmt.Println(t.Name, "的偏移量：", t.Offset) // 直接存取內嵌欄位

	// 多型：*TempSensor 和 *CurrentSensor 都有 Unit 和 Value，都符合 Reader
	for _, r := range []Reader{t, c} {
		fmt.Println("讀值：", report(r))
	}

	// 陷阱：Show 定義在 Sensor 上，呼叫的是 Sensor.Unit，不會「往下」找到 TempSensor.Unit
	fmt.Println(t.Show(), "← 不是 °C！內嵌不是繼承")

	// 內嵌不是「是一種」的關係：下面這行無法編譯
	// var s *Sensor = t
	var s *Sensor = &t.Sensor // 要明確取出內嵌的部分
	fmt.Println("取出內嵌的 Sensor：", s.Name)
}
