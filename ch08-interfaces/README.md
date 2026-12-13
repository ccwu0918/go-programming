# 第 8 章：組合與介面 — 沒有繼承的物件導向

> 本章目標：Go 沒有繼承、沒有 `virtual`、沒有抽象類別。學會用**介面（interface）**做多型，用**內嵌（embedding）**重用程式碼。

## C++ 的多型

```cpp
class Component {                                   // 抽象類別
public:
    virtual complex<double> impedance(double f) = 0; // 純虛擬函式
};
class Resistor : public Component {                 // 繼承
    double r;
public:
    complex<double> impedance(double f) override { return {r, 0}; }
};
```

## Go 的介面：只要「會做這件事」就算數

```go
type Component interface {
	Impedance(freq float64) complex128
}

type Resistor struct{ R float64 }

func (r Resistor) Impedance(freq float64) complex128 {
	return complex(r.R, 0)
}
```

`Resistor` **沒有宣告**自己要實作 `Component`，只要它有 `Impedance(float64) complex128` 這個方法，就自動符合介面。這叫做「隱式實作」，也有人說是「鴨子型別」：會呱呱叫的就是鴨子。

```go
parts := []Component{Resistor{100}, Inductor{10e-3}, Capacitor{1e-6}}
for _, p := range parts {
	fmt.Println(p.Impedance(1000))   // 每個元件各自算自己的阻抗，這就是多型
}
```

| C++ | Go |
|---|---|
| `class D : public B` 繼承 | 沒有繼承 |
| `virtual` 函式、`override` | 介面方法，自動動態分派，不用寫任何關鍵字 |
| 純虛擬函式＋抽象類別 | `interface` |
| 必須明確寫出 `: public Component` | 隱式實作，有方法就符合 |
| 多重繼承（容易出現菱形問題） | 一個型態可以同時符合很多介面；介面也可以組合 |
| `dynamic_cast<Resistor*>(p)` | 型態斷言 `r, ok := p.(Resistor)` 或 type switch |
| 繼承來的成員 | **內嵌（embedding）**：把一個 struct 放進另一個 struct |

💡 **電機系比喻**：介面就像麵包板上的「腳位規格」。不管你插的是哪一家出的運算放大器，只要腳位定義一樣（有相同的方法），電路就能正常工作，不需要它們有「血緣關係」。

## 內嵌：用組合代替繼承

```go
type Sensor struct {
	Name   string
	Offset float64
}

func (s *Sensor) Calibrate(off float64) { s.Offset = off }

type TempSensor struct {
	Sensor        // 內嵌：沒有欄位名稱，只有型態
	Unit string
}

t := TempSensor{Sensor: Sensor{Name: "NTC1"}, Unit: "°C"}
t.Calibrate(-0.3)        // 直接呼叫內嵌 Sensor 的方法
fmt.Println(t.Name)      // 直接存取內嵌 Sensor 的欄位
```

看起來像繼承，但本質是「TempSensor **裡面有一個** Sensor」，而不是「TempSensor **是一種** Sensor」。所以 **`TempSensor` 不能當作 `Sensor` 傳給函式**，要多型請用介面。

## 型態斷言與 type switch

```go
switch c := p.(type) {
case Resistor:
	fmt.Println("電阻", c.R)
case Capacitor:
	fmt.Println("電容", c.C)
default:
	fmt.Println("其他元件")
}
```

## 最重要的兩個標準介面

```go
type Stringer interface { String() string }   // fmt 用它來印你的型態（第 7 章用過）
type error interface    { Error() string }    // error 本身就是一個介面！
```

範例：

- [examples/impedance/main.go](examples/impedance/main.go)：R、L、C 的交流阻抗（介面、多型、type switch）
- [examples/sensors/main.go](examples/sensors/main.go)：感測器家族（內嵌、方法覆蓋、內嵌不是繼承的陷阱）

## 🔍 找錯誤：多型失效

```go
type Sensor struct{}
func (Sensor) Unit() string   { return "?" }
func (s Sensor) Show() string { return "單位：" + s.Unit() }

type Voltmeter struct{ Sensor }
func (Voltmeter) Unit() string { return "V" }

fmt.Println(Voltmeter{}.Show())   // 預期「單位：V」
```

<details><summary>✅ 解答</summary>

印出的是「單位：?」。`Show` 是 `Sensor` 的方法，裡面的 `s` 永遠是 `Sensor`，呼叫的 `s.Unit()` 當然是 `Sensor.Unit`。內嵌**不是繼承**，外層 `Voltmeter` 的 `Unit` 不會像 C++ 的 `virtual` 那樣被「往下」呼叫到。

正確做法：把會變的行為定義成介面（例如 `type Uniter interface{ Unit() string }`），讓 `Show` 接收介面參數：`func Show(u Uniter) string`。

💡 就像萬用電表的旋鈕卡死在同一檔位，不管接什麼元件都顯示同一個單位。
</details>

## 📝 練習

[exercises/types.go](exercises/types.go) 定義了 `Component` 介面和三種元件。請在 [exercises/exercises.go](exercises/exercises.go)：

- 讓 `Resistor`、`Inductor`、`Capacitor` 都實作 `Component`（`Impedance` 與 `Name` 方法）
- 完成 `SeriesImpedance`：串聯元件的總阻抗

```bash
go test ./ch08-interfaces/...
```
