# 第 9 章：錯誤處理與檔案讀寫

> 本章目標：熟悉 Go 的錯誤處理慣例（`error`、包裝、`errors.Is`），用 `os`、`bufio`、`encoding/csv` 做一個資料記錄器，並學會用 `io.Writer`／`io.Reader` 讓程式容易測試。

## 錯誤處理：C、C++、Go 三種風格

| | 做法 | 缺點 |
|---|---|---|
| C | 回傳 `-1`／`NULL`，細節放在全域 `errno` | 很容易忘記檢查 |
| C++ | `throw` 例外，`try`／`catch` 接住 | 看程式碼看不出哪一行可能丟例外 |
| Go | 多回傳一個 `error` 值 | 要寫很多 `if err != nil`，但流程一目了然 |

```go
f, err := os.Open("log.csv")
if err != nil {
	return fmt.Errorf("開啟記錄檔失敗：%w", err)   // %w：把原本的錯誤「包」起來往上傳
}
defer f.Close()                                   // 取代 C 的「每個 return 前都要 fclose」
```

### 包裝與判斷錯誤

```go
if errors.Is(err, os.ErrNotExist) {      // 不管包了幾層，都能判斷根本原因
	fmt.Println("檔案不存在，建立新的")
}
```

### 自訂錯誤型態

`error` 只是一個介面（第 8 章），任何有 `Error() string` 方法的型態都是錯誤：

```go
type RangeError struct {
	Line  int
	Value float64
}

func (e *RangeError) Error() string {
	return fmt.Sprintf("第 %d 行數值 %g 超出量程", e.Line, e.Value)
}
```

### panic 是給「不可能發生」的情況用的

`panic` 長得像例外，但 Go 的慣例是：**可以預期的錯誤（檔案不存在、格式錯誤）一律回傳 `error`**，`panic` 只用在程式本身有 bug 的情況（例如陣列越界）。

## 檔案讀寫對照

| C | Go |
|---|---|
| `fopen("a.txt", "w")` | `os.Create("a.txt")` |
| `fopen("a.txt", "r")` | `os.Open("a.txt")` |
| `fopen("a.txt", "a")` | `os.OpenFile("a.txt", os.O_APPEND\|os.O_CREATE\|os.O_WRONLY, 0644)` |
| `fprintf(fp, ...)` | `fmt.Fprintf(f, ...)` |
| `fgets(buf, n, fp)` 一行一行讀 | `scanner := bufio.NewScanner(f)`，`for scanner.Scan() { scanner.Text() }` |
| 整個檔讀進來 | `data, err := os.ReadFile("a.txt")` |
| 自己用 `strtok` 拆 CSV | `encoding/csv` 套件 |
| `fclose(fp)` | `defer f.Close()` |

## io.Writer 與 io.Reader：讓程式好測試

`os.File`、`os.Stdout`、`strings.Builder`、`bytes.Buffer`、網路連線……全都符合 `io.Writer`（有 `Write` 方法）。所以函式只要接收 `io.Writer`，就能寫到檔案、螢幕或記憶體：

```go
func WriteLog(w io.Writer, recs []Record) error { ... }

WriteLog(os.Stdout, recs)           // 印在螢幕上
WriteLog(f, recs)                   // 寫進檔案
var buf bytes.Buffer
WriteLog(&buf, recs)                // 寫進記憶體，測試時用這個
```

💡 **電機系比喻**：`io.Writer` 就像示波器的 BNC 接頭。不管另一端接的是探棒、訊號產生器還是待測板，只要是 BNC 規格就能接。

範例：[examples/datalogger/main.go](examples/datalogger/main.go) 模擬 10 秒的電壓電流記錄，寫成 CSV 檔，再讀回來計算平均功率。

## 🔍 找錯誤：記錄檔為什麼是空的？

```go
func saveLog(recs []Record) {
	f, _ := os.Create("log.csv")
	w := csv.NewWriter(f)
	for _, r := range recs {
		w.Write([]string{...})
	}
	f.Close()
}
```

<details><summary>✅ 解答</summary>

1. `csv.Writer` 有緩衝區，資料先存在記憶體裡。沒有呼叫 `w.Flush()` 就關檔，緩衝區的內容就丟掉了。
2. `os.Create` 的錯誤被 `_` 丟掉，開檔失敗時 `f` 是 `nil`，後面會 panic。
3. `w.Write` 和 `f.Close` 的錯誤也都沒檢查，而且應該用 `defer f.Close()`。

💡 就像資料記錄器按了「停止」卻沒按「儲存」，記憶卡裡什麼都沒有。
</details>

## 📝 練習

完成 [exercises/exercises.go](exercises/exercises.go)：

- `WriteLog`：把量測紀錄寫成 CSV（含表頭）
- `ReadLog`：讀回 CSV；格式錯誤時回傳 error，電壓超出量程時回傳 `*RangeError`

```bash
go test ./ch09-errors-files/...
```
