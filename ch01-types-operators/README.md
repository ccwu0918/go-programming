# 第 1 章：變數、資料型態與運算子

> 本章目標：用 Go 的方式宣告變數，避開型態轉換與整數除法的陷阱，並用位元運算操作暫存器。

## 宣告變數

| C／C++ | Go | 說明 |
|---|---|---|
| `int n = 5;` | `var n int = 5` | 型態寫在名稱**後面** |
| `auto v = 3.3;`（C++11） | `v := 3.3` | `:=` 自動推斷型態，**只能在函式裡用**，最常用 |
| `int count;`（值不確定！） | `var count int` | Go 的變數一定有**零值**：數字是 0、字串是 `""`、布林是 `false` |
| `const double PI = 3.14159;` | `const Pi = 3.14159` | 常數 |
| `#define LED_PIN 13` | `const LEDPin = 13` | Go 沒有前置處理器 |

⚠️ 宣告了卻沒用到的**區域變數**會編譯失敗（跟沒用到的 import 一樣）。

## 資料型態對照

| 用途 | C／C++ | Go |
|---|---|---|
| 整數 | `int`（大小看平台） | `int`（64 位元系統上是 64 位元） |
| 固定大小整數 | `int8_t`、`uint16_t`、`uint32_t` | `int8`、`uint16`、`uint32`（內建，不用 include） |
| 位元組 | `unsigned char` | `byte`（就是 `uint8`） |
| 浮點數 | `float`、`double` | `float32`、`float64`（一般都用 `float64`） |
| 複數 | `std::complex<double>` | `complex128`（內建！交流電路很好用，第 10 章會用到） |
| 布林 | `bool`（C 要 `<stdbool.h>`） | `bool`，**不能**用 0／1 代替 |
| 字元 | `char` | `rune`（一個 Unicode 字元，例如 `'電'`） |
| 字串 | `char[]`、`std::string` | `string`（不可變） |

### ⚠️ Go 沒有隱式型態轉換

```c
int ma = 20;
double amp = ma / 1000.0;   // C：int 自動轉成 double，OK
```

```go
ma := 20
amp := ma / 1000.0          // 編譯錯誤？不會 —— 1000.0 是「無型態常數」，會被轉成 int，結果是 0！
amp := float64(ma) / 1000   // ✅ 正確：明確轉型
```

```go
var v float64 = 3.3
var r int = 100
i := v / r                  // ❌ 編譯錯誤：mismatched types float64 and int
i := v / float64(r)         // ✅
```

💡 **比喻**：C 會偷偷幫你把 5V 訊號接到 3.3V 的腳位上，Go 會要求你先接一顆電位轉換器（明確轉型），雖然麻煩，但不會燒 IC。

## 運算子

算術、比較、邏輯運算子跟 C 一模一樣（`+ - * / %`、`== != < >`、`&& || !`），差別在：

| | C／C++ | Go |
|---|---|---|
| `i++` | 是運算式，可以寫 `a = i++` | 是**敘述**，只能單獨一行，沒有 `++i` |
| 三元運算子 `a ? b : c` | 有 | **沒有**，請用 `if` |
| 整數除法 | `7 / 2 == 3` | 一樣是 `3`，要小數請先轉 `float64` |

### 🔌 位元運算 — 系統程式與嵌入式必備

| 運算 | C／C++ | Go | 暫存器用途 |
|---|---|---|---|
| AND | `&` | `&` | 讀取某一位元 |
| OR | `\|` | `\|` | 設定某一位元為 1 |
| XOR | `^` | `^` | 反轉某一位元 |
| NOT | `~x` | `^x` | 全部反相（Go 用 `^`！） |
| AND NOT（清除） | `x & ~mask` | `x &^ mask` | 把某些位元清成 0 |
| 左／右移 | `<<`、`>>` | `<<`、`>>` | 產生遮罩 `1 << n` |

範例：[examples/register/main.go](examples/register/main.go) 用 `uint8` 模擬一個 GPIO 輸出暫存器，逐一點亮、熄滅 LED。

```bash
go run ./ch01-types-operators/examples/register
```

## 數學函式：`<cmath>` → `math`

| C／C++ | Go |
|---|---|
| `sqrt(x)`、`pow(x, y)`、`fabs(x)` | `math.Sqrt(x)`、`math.Pow(x, y)`、`math.Abs(x)` |
| `M_PI` | `math.Pi` |
| `std::max(a, b)` | `max(a, b)`（Go 1.21 起內建） |
| `log10(x)` | `math.Log10(x)` |

範例：[examples/ohm/main.go](examples/ohm/main.go) 計算歐姆定律、功率與分貝。

## 🔍 找錯誤

想把 250 mA 換算成安培並算功率，為什麼結果是 0？

```go
current := 250 / 1000
power := current * 12.0
fmt.Println(power)
```

<details><summary>✅ 解答</summary>

`250 / 1000` 兩邊都是整數，整數除法結果是 `0`，`current` 的型態也就被推斷成 `int`。改成 `current := 250.0 / 1000` 或 `current := float64(250) / 1000`。

💡 就像用整數檔位的電表量 0.25 A，顯示永遠是 0。
</details>

## 📝 練習

完成 [exercises/exercises.go](exercises/exercises.go) 的四個函式：

- `Current(v, r)`：歐姆定律 I = V / R
- `SetBit`、`ClearBit`、`TestBit`：操作 8 位元暫存器的第 n 個位元

```bash
go test ./ch01-types-operators/...
```
