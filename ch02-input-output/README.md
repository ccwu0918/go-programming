# 第 2 章：格式化輸出與輸入

> 本章目標：用 `fmt` 套件取代 `printf`／`scanf` 和 `cout`／`cin`，並學會 Go 處理輸入錯誤的方式。

## 輸出：`printf`／`cout` → `fmt`

| 需求 | C | C++ | Go |
|---|---|---|---|
| 印出並換行 | `printf("%d\n", n);` | `cout << n << endl;` | `fmt.Println(n)` |
| 格式化 | `printf("%.2f V\n", v);` | `cout << fixed << setprecision(2) << v;` | `fmt.Printf("%.2f V\n", v)` |
| 格式化成字串 | `sprintf(buf, ...)`（小心溢位） | `ostringstream` | `s := fmt.Sprintf(...)`（不會溢位） |

### 格式化符號

| 符號 | 意義 | C 的對應 |
|---|---|---|
| `%d` | 整數 | `%d`、`%ld`、`%lld` 全部統一成 `%d` |
| `%f`、`%.3f`、`%e` | 浮點數 | `%f`、`%lf` 統一 |
| `%s` | 字串 | `%s` |
| `%c` | 字元（rune） | `%c` |
| `%b`、`%o`、`%x`、`%X` | 二、八、十六進位 | C 沒有 `%b` |
| `%08b` | 補零到 8 位 | — |
| `%v` | **任何值的預設格式**（陣列、結構都能印） | 無 |
| `%+v` | 結構連欄位名稱一起印 | 無 |
| `%T` | 印出型態 | 無 |
| `%q` | 加上引號的字串 | 無 |
| `%6.2f`、`%-10s` | 寬度與靠左 | 同 C |

💡 **電機系比喻**：`%v` 就像示波器的 Auto 鍵 —— 不知道訊號長怎樣時先按它，它會自己找到合適的顯示方式。

⚠️ Go 的格式字串**型態不對不會當機**，而是印出 `%!d(string=abc)` 這種提示，`go vet` 也會事先幫你抓出來。

範例：[examples/report/main.go](examples/report/main.go) 印出一張對齊的量測報表。

## 輸入：`scanf`／`cin` → `fmt.Scan`、`bufio`

```c
double v, r;
scanf("%lf %lf", &v, &r);       // 忘了 & 就當機
```

```go
var v, r float64
n, err := fmt.Scan(&v, &r)      // 一樣要傳位址；回傳成功讀到幾個值和錯誤
if err != nil {
	fmt.Println("輸入格式錯誤：", err)
	return
}
```

| 情境 | Go 的寫法 |
|---|---|
| 讀以空白分隔的數值 | `fmt.Scan(&a, &b)` |
| 讀一整行（含空白） | `bufio.NewScanner(os.Stdin)`，`scanner.Scan()` 後用 `scanner.Text()` |
| 從字串解析 | `fmt.Sscan(line, &a, &b)` 或 `strconv.ParseFloat(s, 64)` |

### Go 的錯誤處理習慣：回傳 `error`

C 的 `scanf` 回傳讀到幾個值，很多人根本不檢查；Go 的函式習慣**多回傳一個 `error`**，呼叫端一定要處理：

```go
x, err := strconv.ParseFloat("3.3V", 64)
if err != nil {
	// err 的內容：strconv.ParseFloat: parsing "3.3V": invalid syntax
}
```

範例：[examples/ohmcalc/main.go](examples/ohmcalc/main.go) 歐姆定律計算機，從鍵盤讀電壓和電阻。

```bash
go run ./ch02-input-output/examples/ohmcalc           # 自己輸入
echo "12 470" | go run ./ch02-input-output/examples/ohmcalc   # 用管線餵資料（Colab 用這種）
```

## 🔍 找錯誤

```go
var v float64
fmt.Scan(v)
fmt.Printf("電壓 = %d V\n", v)
```

<details><summary>✅ 解答</summary>

1. `fmt.Scan(v)` 要傳位址 `&v`，否則讀不進來（`Scan` 會回傳錯誤，但這裡沒檢查）。
2. `v` 是 `float64`，格式要用 `%f` 或 `%v`，用 `%d` 會印出 `%!d(float64=0)`。
3. 沒有檢查 `Scan` 回傳的 `err`。

執行 `go vet` 可以直接抓到第 1、2 點。
</details>

## 📝 練習

完成 [exercises/exercises.go](exercises/exercises.go)：

- `FormatReading("電壓", 3.3, "V")` 回傳 `"電壓: 3.30 V"`
- `ParseVR("12 470")` 解析出電壓和電阻；格式錯誤或電阻 ≤ 0 時回傳 `error`

```bash
go test ./ch02-input-output/...
```
