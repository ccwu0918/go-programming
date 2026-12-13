# 第 5 章：函式

> 本章目標：用 Go 的多回傳值與 `error` 取代 C 的「回傳錯誤碼＋輸出參數」，並了解 Go 為什麼沒有預設參數和函式多載，以及要用什麼代替。

## 基本語法

```c
double power(double v, double i) {      // C：回傳型態寫在前面
    return v * i;
}
```

```go
func power(v, i float64) float64 {      // Go：回傳型態寫在後面；同型態參數可合併
	return v * i
}
```

- 不用先寫函式原型（prototype），定義在 `main` 後面也能呼叫。
- 同一個套件裡的函式彼此直接看得到，不需要標頭檔。

## 多回傳值與 error

C 要回傳兩個值，只能用指標當輸出參數，錯誤則靠特殊回傳值：

```c
int divider(double vin, double r1, double r2, double *vout) {
    if (r1 + r2 == 0) return -1;     // 錯誤碼
    *vout = vin * r2 / (r1 + r2);
    return 0;
}
```

Go 直接回傳兩個值，第二個是 `error`：

```go
func divider(vin, r1, r2 float64) (float64, error) {
	if r1+r2 <= 0 {
		return 0, errors.New("電阻總和必須大於 0")
	}
	return vin * r2 / (r1 + r2), nil     // nil 表示沒有錯誤
}

vout, err := divider(5, 10e3, 10e3)
if err != nil {
	log.Fatal(err)
}
```

`if err != nil` 是 Go 程式裡最常見的一行。錯誤是**一般的值**，不是例外（exception），所以錯誤處理的流程一眼就看得到。

## Go 沒有預設參數與函式多載

| C++ 功能 | Go 的替代做法 |
|---|---|
| 預設參數 `double loss(double i, double r = 0.5)` | 另寫一個函式，或傳入設定用的 struct |
| 函式多載 `parallel(r1, r2)`、`parallel(r1, r2, r3)` | **可變參數** `func parallel(rs ...float64)` |
| 函式多載 `area(int)`、`area(double)` | 取不同名字，或用泛型（generics） |

```go
func parallel(rs ...float64) float64 {   // rs 在函式裡是 []float64
	sum := 0.0
	for _, r := range rs {
		sum += 1 / r
	}
	return 1 / sum
}

parallel(100, 100)            // 50
parallel(1e3, 2e3, 2e3)       // 500
values := []float64{10, 10}
parallel(values...)           // 把切片展開傳入
```

💡 **電機系比喻**：C++ 的多載像一顆 IC 有好幾種封裝，腳位一樣名字也一樣，要看你插哪種座才知道用哪個；Go 堅持一個名字只對應一種用法，看程式碼就知道呼叫到哪一個。

## 函式是一等公民：閉包

函式可以當參數、當回傳值，還能「記住」建立時的變數（閉包）：

```go
func newCalibrator(gain, offset float64) func(float64) float64 {
	return func(raw float64) float64 {
		return raw*gain + offset          // 記住了 gain 和 offset
	}
}

ch1 := newCalibrator(1.02, -0.05)
fmt.Println(ch1(3.3))
```

## defer：離開函式前一定執行

```go
func measure() {
	fmt.Println("開啟量測電源")
	defer fmt.Println("關閉量測電源")      // 不管從哪裡 return，最後都會執行
	...
}
```

`defer` 取代了 C 裡「每個 return 前都要記得 `fclose`、`free`」的麻煩，第 9 章開檔案時會大量使用。

範例：

- [examples/divider/main.go](examples/divider/main.go)：分壓電路（多回傳值、error）
- [examples/parallel/main.go](examples/parallel/main.go)：並聯電阻（可變參數）
- [examples/calibrate/main.go](examples/calibrate/main.go)：感測器校正（閉包、defer）

## 🔍 找錯誤：被忽略的錯誤

```go
vout, _ := divider(5, 0, 0)
fmt.Printf("輸出 %.2f V\n", vout)
```

<details><summary>✅ 解答</summary>

用 `_` 把 `error` 丟掉了，程式會印出「輸出 0.00 V」，看起來像正常的量測結果。Go 允許你用 `_` 忽略回傳值，但**丟掉 error 幾乎都是錯的**。就像電表顯示「OL」（超出量程）時，你卻把它當成 0 記下來。
</details>

## 📝 練習

完成 [exercises/exercises.go](exercises/exercises.go)：

- `Divider`：分壓電路輸出電壓，電阻不合理時回傳 error
- `Parallel`：任意個電阻並聯（可變參數），沒有電阻或電阻 ≤ 0 時回傳 error
- `NewCalibrator`：回傳一個校正函式（閉包）

```bash
go test ./ch05-functions/...
```
