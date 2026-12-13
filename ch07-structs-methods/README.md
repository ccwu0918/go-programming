# 第 7 章：struct 與方法 — Go 的「類別」

> 本章目標：Go 沒有 `class`。學會用 `struct`＋方法＋大小寫來做到 C++ 類別的封裝、建構子和成員函式。

## 從 C++ class 到 Go struct

```cpp
class Motor {
private:
    int rpm;
    int maxRPM;
public:
    Motor(int max) : rpm(0), maxRPM(max) {}     // 建構子
    bool setRPM(int r) {
        if (r < 0 || r > maxRPM) return false;
        rpm = r;
        return true;
    }
    int getRPM() const { return rpm; }
};
```

```go
type Motor struct {
	rpm    int          // 小寫開頭：只有同一個套件看得到（≈ private）
	maxRPM int
}

func NewMotor(max int) *Motor {             // 慣例：NewXxx 當建構子
	return &Motor{maxRPM: max}
}

func (m *Motor) SetRPM(r int) error {       // 方法：func 和名稱中間多了「接收者」
	if r < 0 || r > m.maxRPM {
		return fmt.Errorf("轉速 %d 超出範圍 0~%d", r, m.maxRPM)
	}
	m.rpm = r
	return nil
}

func (m *Motor) RPM() int { return m.rpm } // 慣例：getter 不加 Get
```

| C++ | Go |
|---|---|
| `class` | `struct` 加上方法 |
| 成員函式寫在 class 裡面 | 方法寫在 struct **外面**，用接收者 `(m *Motor)` 綁定 |
| `this->rpm` | `m.rpm`（接收者名稱自己取，習慣用型態的第一個字母） |
| `private:`／`public:` | **名稱大小寫**：小寫＝套件內可見，大寫＝公開 |
| 存取控制的單位是 class | 存取控制的單位是**套件**（同套件的程式都看得到小寫欄位） |
| 建構子 `Motor(int)` | 一般函式 `NewMotor(int) *Motor` |
| 解構子 `~Motor()` | 沒有；需要收尾時寫 `Close()` 方法並用 `defer` 呼叫 |
| `static int count;` | 套件層級的變數 `var motorCount int` |
| `const` 成員函式 | 用**值接收者** `(m Motor)`，拿到的是複本 |
| 運算子多載 `operator<<` | 實作 `String() string` 方法，`fmt` 就會用它來印 |

## 指標接收者 vs 值接收者

```go
func (m *Motor) SetRPM(r int) error   // 指標接收者：可以修改 m
func (m Motor) String() string        // 值接收者：拿到複本，改了也沒用
```

規則很簡單：**要修改欄位、或 struct 很大，就用指標接收者**。同一個型態的方法通常統一用指標接收者。

## 建立 struct 的幾種方式

```go
m1 := Motor{maxRPM: 3000}            // 指名欄位（建議），沒寫的欄位是零值
m2 := &Motor{maxRPM: 3000}           // 直接拿指標
m3 := NewMotor(3000)                 // 透過建構函式（欄位需要檢查或計算時用這個）
var m4 Motor                         // 全部零值，也是合法可用的
```

💡 **電機系比喻**：struct 的小寫欄位就像馬達驅動器的內部暫存器，大寫方法是面板上的旋鈕。使用者只能轉旋鈕（而且旋鈕有限位），不能打開機殼直接改暫存器。

範例：[motor/motor.go](motor/motor.go) 定義一個馬達控制器套件，[examples/motorctl/main.go](examples/motorctl/main.go) 從**另一個套件**使用它，所以只看得到大寫開頭的東西。

```bash
go run ./ch07-structs-methods/examples/motorctl
```

## 🔍 找錯誤：碰不到的成員

在 `examples/motorctl/main.go` 裡加上這行：

```go
m := motor.New("主軸", 3000)
m.rpm = 99999
```

<details><summary>✅ 解答</summary>

編譯錯誤：`m.rpm undefined (type *motor.Motor has no field or method rpm)`。從套件外面看，小寫欄位就像不存在一樣。`rpm` 是小寫，只有 `motor` 套件自己看得到。要改轉速必須呼叫 `m.SetRPM(...)`，而 `SetRPM` 會檢查範圍 —— 這就是封裝。

💡 就像電源供應器的面板有限壓旋鈕：使用者只能在安全範圍內調整，而不是把變壓器拆開來改。
</details>

## 📝 練習

[exercises/types.go](exercises/types.go) 已經定義好 `Motor` 的欄位，請在 [exercises/exercises.go](exercises/exercises.go) 完成它的建構函式和方法：

- `NewMotor`、`Start`、`Stop`、`Running`、`SetRPM`、`RPM`、`String`

```bash
go test ./ch07-structs-methods/...
```
