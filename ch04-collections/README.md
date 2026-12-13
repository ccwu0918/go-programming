# 第 4 章：陣列、切片、map 與字串

> 本章目標：分清楚固定大小的陣列和會自己長大的切片（slice），學會用 map 查表，並處理含中文的字串。

## 陣列（array）：大小固定

```c
double kwh[24];               // C：內容是垃圾值
int n = sizeof(kwh) / sizeof(kwh[0]);
```

```go
var kwh [24]float64           // Go：全部是零值 0
n := len(kwh)                 // 長度用 len()
```

| | C／C++ | Go |
|---|---|---|
| 越界存取 `kwh[24]` | 未定義行為，可能讀到垃圾或當機 | 常數索引**編譯錯誤**；執行期越界會 **panic** 並指出哪一行 |
| 陣列指定給另一個變數 | 不行（C）／複製（`std::array`） | **整個複製**一份 |
| 陣列傳進函式 | 退化成指標 | **整個複製**一份（所以實務上多用切片） |

## 切片（slice）：Go 最常用的資料結構

切片就是 C++ 的 `std::vector`：長度可變、底層是一塊連續記憶體。

| C++ `vector` | Go slice |
|---|---|
| `vector<double> v;` | `var v []float64` |
| `vector<double> v = {1.2, 3.4};` | `v := []float64{1.2, 3.4}` |
| `vector<double> v(n);` | `v := make([]float64, n)` |
| `v.push_back(x);` | `v = append(v, x)`（要接回傳值！） |
| `v.size()` | `len(v)` |
| `for (auto x : v)` | `for _, x := range v` |
| 取一段 | `v[2:5]`（第 2～4 個元素，**共用**同一塊記憶體） |

```go
samples := []float64{}            // 空切片
for i := range 8 {
	samples = append(samples, math.Sin(float64(i)))
}
window := samples[2:5]            // 不複製，修改 window 會改到 samples
```

💡 **電機系比喻**：陣列像焊死在板子上的 24 顆 EEPROM；切片像示波器的記憶體視窗 —— 你可以在同一段波形上框出不同的區段觀察，框出來的只是「視窗」，資料本身只有一份。

## map：查表

```cpp
std::map<std::string, int> stock;   // C++
stock["R"] += 1;
```

```go
stock := map[string]int{}           // Go
stock["R"]++                        // 不存在的鍵讀出來是零值，所以可以直接 ++
qty, ok := stock["C"]               // ok 告訴你這個鍵到底存不存在
delete(stock, "R")
```

⚠️ Go 的 map **走訪順序是隨機的**，要排序請把鍵取出來用 `slices.Sort`。

## 字串：UTF-8 與 rune

```go
s := "R1=4.7kΩ"
fmt.Println(len(s))                    // 9：位元組數（Ω 佔 2 個位元組）
fmt.Println(utf8.RuneCountInString(s)) // 8：字元數
for i, r := range s {                  // range 字串會一次取出一個字元（rune）
	fmt.Println(i, string(r))
}
```

| C | Go |
|---|---|
| `strlen(s)` | `len(s)`（位元組數） |
| `strcmp(a, b) == 0` | `a == b` |
| `strcat`、`strcpy`（小心溢位） | `a + b`、`strings.Builder` |
| `strtok(s, ",")` | `strings.Split(s, ",")` |
| `strstr(s, "R")` | `strings.Contains(s, "R")`、`strings.Index` |
| `atof(s)` | `strconv.ParseFloat(s, 64)`（有錯誤回傳） |

範例：

- [examples/kwh/main.go](examples/kwh/main.go)：一天 24 小時用電量（陣列）
- [examples/signal/main.go](examples/signal/main.go)：取樣訊號的平均、峰對峰值、RMS（切片、append）
- [examples/bom/main.go](examples/bom/main.go)：解析 BOM 表的元件標記（字串、map、排序）

## 🔍 找錯誤：消失的資料

```go
func addSample(buf []float64, x float64) {
	buf = append(buf, x)
}

func main() {
	var buf []float64
	addSample(buf, 3.3)
	fmt.Println(len(buf))   // 預期 1，結果 0
}
```

<details><summary>✅ 解答</summary>

`append` 可能會配置一塊新的記憶體並回傳**新的切片**，但函式裡的 `buf` 只是一份複本，新切片沒有傳回 `main`。正確寫法是讓函式回傳新切片：`buf = addSample(buf, 3.3)`，就像標準寫法 `buf = append(buf, x)` 一樣一定要接住回傳值。
</details>

## 📝 練習

完成 [exercises/exercises.go](exercises/exercises.go)：

- `Stats`：計算取樣值的平均、峰對峰值（Vpp）與有效值（RMS）
- `PeakHour`：找出 24 小時中用電最多的時段
- `CountParts`：統計 BOM 字串中各類元件的數量

```bash
go test ./ch04-collections/...
```
