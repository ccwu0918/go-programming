# 第 11 章（進階）：goroutine 與 channel

> 本章目標：體驗 Go 最大的特色 —— 用 `go` 關鍵字開啟輕量執行緒，用 channel 在它們之間傳資料。這是 C／C++ 很難寫對、Go 卻很自然的部分。

## 從 pthread 到 goroutine

```c
#include <pthread.h>
void *worker(void *arg) { ... }
pthread_t t;
pthread_create(&t, NULL, worker, &data);
pthread_join(t, NULL);
```

```go
go worker(data)            // 只要在函式呼叫前面加上 go
```

| | C pthread／C++ `std::thread` | Go goroutine |
|---|---|---|
| 建立成本 | 一條 OS 執行緒，約 1～8 MB 堆疊 | 約 2 KB 起跳，一台筆電開十萬個都沒問題 |
| 等待結束 | `pthread_join` | `sync.WaitGroup` |
| 共享資料 | mutex 保護共享變數 | 偏好用 **channel 傳遞資料**；必要時也有 `sync.Mutex` |
| 偵測資料競爭 | 另外裝工具 | 內建：`go test -race`、`go run -race` |

Go 的設計哲學：

> 不要透過共享記憶體來溝通，而是透過溝通來共享記憶體。

## channel：goroutine 之間的管線

```go
ch := make(chan float64)      // 建立一條傳 float64 的 channel
go func() {
	ch <- 3.3                 // 送出（另一端還沒收時會等待）
}()
v := <-ch                     // 接收
```

```go
for v := range ch { ... }     // 一直收到 channel 被 close 為止
close(ch)                     // 送方用完要關閉
```

💡 **電機系比喻**：goroutine 像多個同時運作的 ADC 通道，channel 像通道之間的 FIFO。每個通道只管把取樣值丟進 FIFO，後端的處理器從 FIFO 拿資料，彼此不必知道對方的內部狀態。

## WaitGroup：等所有 goroutine 做完

```go
var wg sync.WaitGroup
for ch := range 4 {
	wg.Add(1)
	go func() {
		defer wg.Done()
		sample(ch)            // Go 1.22 起，迴圈變數每一輪都是新的，可以直接用
	}()
}
wg.Wait()
```

範例：

- [examples/adc/main.go](examples/adc/main.go)：4 個 ADC 通道同時取樣、計算 RMS（WaitGroup、結果寫入各自的位置）
- [examples/pipeline/main.go](examples/pipeline/main.go)：取樣 → 濾波 → 告警 三段管線（channel、select、逾時）

```bash
go run -race ./ch11-concurrency/examples/adc
```

## 🔍 找錯誤：計數器為什麼不準？

```go
count := 0
var wg sync.WaitGroup
for range 1000 {
	wg.Add(1)
	go func() {
		defer wg.Done()
		count++
	}()
}
wg.Wait()
fmt.Println(count)   // 不一定是 1000
```

<details><summary>✅ 解答</summary>

1000 個 goroutine 同時對 `count` 做「讀出、加 1、寫回」，彼此會互相覆蓋，這叫**資料競爭（data race）**。用 `go run -race` 執行會直接告訴你哪兩行在競爭。修正方式：用 `sync.Mutex` 保護、改用 `sync/atomic` 的 `atomic.Int64`，或讓每個 goroutine 把結果送進 channel，由一個地方統一加總。
</details>

## 📝 練習

完成 [exercises/exercises.go](exercises/exercises.go)：

- `ParallelRMS`：每個通道開一個 goroutine 計算 RMS，結果依通道順序回傳
- `SumChannel`：從 channel 收資料直到關閉，回傳總和

```bash
go test -race ./ch11-concurrency/...
```
