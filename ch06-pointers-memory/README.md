# 第 6 章：指標與記憶體

> 本章目標：Go 保留了指標，卻拿掉了 C 最危險的部分。弄清楚哪些東西「傳值」、哪些「傳指標」，以及沒有 `free` 之後記憶體怎麼管理。

## 指標還在，語法幾乎一樣

```c
int v = 5;
int *p = &v;
*p = 10;          // v 變成 10
```

```go
v := 5
p := &v           // p 的型態是 *int
*p = 10           // v 變成 10
```

## 被拿掉的危險功能

| C／C++ | Go |
|---|---|
| 指標運算 `p++`、`*(p + 3)` | **不能**做指標運算，要走訪請用切片 |
| 未初始化的指標（指向隨機位址） | 指標的零值一定是 `nil` |
| 對 `NULL` 解參考：當機（segmentation fault） | 對 `nil` 解參考：**panic**，並印出出錯的檔名和行號 |
| 回傳區域變數的位址：懸空指標 | 完全合法，編譯器會自動把變數放到 heap 上 |
| `malloc`／`free`、`new`／`delete` | 只有 `new`／`make` 配置，**沒有釋放**，由垃圾回收（GC）處理 |
| 記憶體洩漏、重複 free | 不會發生（只要不再參考就會被回收） |
| C++ 參考 `int &r = v;` | **沒有參考**，一律用指標 |

```go
func newSample() *float64 {
	v := 3.3
	return &v       // C 裡這是經典 bug；Go 裡完全正確
}
```

💡 **電機系比喻**：C 的指標像一支可以戳到板子上任何一點的探棒，戳錯地方就短路；Go 的指標只能夾在「有標示的測試點」上，而且用完不必自己收線 —— GC 會幫你收。

## 傳值 vs 傳指標

Go 的參數**一律傳值（複製一份）**。差別只在「複製的是什麼」：

| 型態 | 傳進函式時複製了什麼 | 函式裡修改會影響呼叫端嗎？ |
|---|---|---|
| `int`、`float64`、`bool` | 數值本身 | ❌ |
| 陣列 `[8]float64` | **整個陣列** | ❌ |
| `struct` | **整個 struct** | ❌ |
| 指標 `*float64`、`*Sensor` | 位址 | ✅ 透過 `*p` 修改 |
| 切片 `[]float64` | 「標頭」（指向底層陣列的指標＋長度＋容量） | ✅ 修改元素會影響；但 `append` 長度不會傳回 |
| `map` | 內部指標 | ✅ |

```go
func calibrateCopy(v float64)   { v += 0.1 }   // 改到的是複本
func calibrate(v *float64)      { *v += 0.1 }  // 改到原本的變數

reading := 3.2
calibrateCopy(reading)   // reading 還是 3.2
calibrate(&reading)      // reading 變成 3.3
```

## new 與 make

| | 用途 | 回傳 |
|---|---|---|
| `new(T)` | 配置一個 T 的零值 | `*T`（指標） |
| `make([]T, n)` | 建立切片 | `[]T` |
| `make(map[K]V)` | 建立 map | `map[K]V` |
| `make(chan T)` | 建立 channel（第 11 章） | `chan T` |

實務上 `new` 很少用，大多寫 `&Sensor{...}` 或 `make(...)`。

```c
double *buf = malloc(n * sizeof(double));   // C：執行時才決定大小
...
free(buf);                                  // 忘了就洩漏
```

```go
buf := make([]float64, n)   // Go：執行時決定大小，不用 free
```

範例：

- [examples/swap/main.go](examples/swap/main.go)：交換兩個變數、傳值與傳指標
- [examples/buffer/main.go](examples/buffer/main.go)：執行時才決定大小的取樣緩衝區、nil 指標 panic

## 🔍 找錯誤：校正值為什麼沒有改變？

```go
type Sensor struct{ Offset float64 }

func calibrate(s Sensor) { s.Offset = 0.05 }

func main() {
	s := Sensor{}
	calibrate(s)
	fmt.Println(s.Offset)   // 預期 0.05，結果 0
}
```

<details><summary>✅ 解答</summary>

`struct` 傳進函式時會**整個複製**，函式改到的是複本。改成 `func calibrate(s *Sensor)`，呼叫時寫 `calibrate(&s)`。注意 Go 透過指標存取欄位不用寫 `s->Offset`，一樣用 `s.Offset`，編譯器會自動解參考。

💡 就像把示波器的截圖拿去調整，原本的訊號當然不會改變。
</details>

## 📝 練習

完成 [exercises/exercises.go](exercises/exercises.go)：

- `Swap`：用指標交換兩個整數
- `Calibrate`：透過指標修改一個量測值
- `CalibrateAll`：直接修改切片裡的每個值（不回傳）
- `Larger`：回傳指向較大值的指標

```bash
go test ./ch06-pointers-memory/...
```
