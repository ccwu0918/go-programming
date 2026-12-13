# 第 3 章：流程控制

> 本章目標：掌握 Go 精簡過的流程控制 —— 只有一種迴圈、`switch` 不會穿透、`if` 可以帶初始化。

## if / else

```c
if (v >= 4.0) {
    printf("滿電\n");
} else if (v >= 3.4) {
    printf("正常\n");
}
```

```go
if v >= 4.0 {          // 條件不加括號，大括號一定要有
	fmt.Println("滿電")
} else if v >= 3.4 {   // else 必須跟 } 在同一行
	fmt.Println("正常")
}
```

Go 獨有：**if 可以先做一個初始化敘述**，變數只活在這個 if 裡，常用在錯誤處理：

```go
if r, err := strconv.ParseFloat(s, 64); err != nil {
	fmt.Println("格式錯誤")
} else {
	fmt.Println("電阻 =", r)
}
// 這裡已經看不到 r 和 err
```

⚠️ 條件一定要是 `bool`。C 的 `if (count)`、`if (ptr)` 在 Go 要寫成 `if count != 0`、`if ptr != nil`。
⚠️ C 經典錯誤 `if (v = 0)` 在 Go 是**編譯錯誤**，不會默默把 v 改成 0。

## switch — 預設不穿透

| | C／C++ | Go |
|---|---|---|
| 每個 case 結尾 | 要寫 `break`，忘了就穿透 | **自動結束**，不用 `break` |
| 想要穿透 | 不寫 `break` | 明確寫 `fallthrough` |
| 一個 case 多個值 | `case 1: case 2:` | `case 1, 2:` |
| case 的型態 | 只能整數、字元 | 字串、浮點數都可以 |
| 沒有運算式的 switch | 無 | `switch { case v > 4: ... }`，取代一長串 if-else |

```go
switch color {
case "黑":
	digit = 0
case "棕":
	digit = 1
case "紅":
	digit = 2
default:
	digit = -1
}
```

💡 **電機系比喻**：C 的 switch 像沒有隔離的多工器（MUX），選了通道 2，後面所有通道的訊號也會一起流出來；Go 的 switch 每個通道都有隔離。

## 迴圈：Go 只有 `for`

| C／C++ | Go |
|---|---|
| `for (int i = 0; i < 10; i++)` | `for i := 0; i < 10; i++` 或 `for i := range 10`（Go 1.22） |
| `while (v < 4.9)` | `for v < 4.9` |
| `while (1)`、`for (;;)` | `for` |
| `do { ... } while (cond);` | `for { ...; if !cond { break } }` |
| `for (auto x : vec)`（C++11） | `for i, x := range slice` |

`break`、`continue` 用法相同。Go 另外可以用**標籤**直接跳出外層迴圈，不必再設旗標變數：

```go
outer:
	for row := range 8 {
		for col := range 8 {
			if fault(row, col) {
				break outer   // 直接跳出兩層迴圈
			}
		}
	}
```

範例：

- [examples/battery/main.go](examples/battery/main.go)：鋰電池電量指示燈（if、無運算式 switch）
- [examples/colorcode/main.go](examples/colorcode/main.go)：四環電阻色碼（switch、字串 case）
- [examples/rccharge/main.go](examples/rccharge/main.go)：RC 電路充電模擬（for 當 while 用）
- [examples/ledmatrix/main.go](examples/ledmatrix/main.go)：8×8 LED 點矩陣（巢狀迴圈、標籤 break）

## 🔍 找錯誤：從 C 移植過來的 switch

在 C 裡，下面這段只會印出「通道 2」嗎？搬到 Go 之後呢？

```go
ch := 2
switch ch {
case 1:
	fmt.Println("通道 1")
case 2:
	fmt.Println("通道 2")
	fallthrough
case 3:
	fmt.Println("通道 3")
}
```

<details><summary>✅ 解答</summary>

會印出「通道 2」和「通道 3」。Go 預設不穿透，但 `fallthrough` 會**無條件**執行下一個 case（連條件都不檢查）。把 C 程式移植到 Go 時，最常見的錯誤就是把 C 裡「故意不寫 break」的地方全部改成 `fallthrough`，卻沒想清楚是不是真的需要。
</details>

## 📝 練習

完成 [exercises/exercises.go](exercises/exercises.go)：

- `BatteryLevel`：依鋰電池電壓回傳狀態
- `ColorDigit`：電阻色碼顏色 → 數字
- `IsLeapYear`：判斷閏年
- `TimeConstantsTo`：RC 電路至少要幾個時間常數 τ，電容電壓才會達到指定百分比

```bash
go test ./ch03-control-flow/...
```
