# 第 0 章：從 C／C++ 到 Go — 環境與第一個程式

> 本章目標：裝好 Go、跑出第一個程式，並看懂 Go 和 C／C++ 在「專案結構」上最大的不同。

## 為什麼資工系要學 Go？

Docker、Kubernetes、Terraform、Prometheus 這些雲端與 DevOps 的核心工具都是用 Go 寫的；後端服務、微服務、命令列工具也大量使用 Go。學過 C／C++ 再學 Go，可以很快看懂這些系統的原始碼，也是進入雲端與後端工程領域的捷徑。

| | C | C++ | Go |
|---|---|---|---|
| 誕生 | 1972，Bell Labs | 1985，Bell Labs | 2009，Google（設計者包含 C 的作者 Ken Thompson） |
| 記憶體管理 | `malloc` / `free` 自己管 | `new` / `delete`、智慧指標 | 垃圾回收（GC），不用自己釋放 |
| 物件導向 | 沒有 | class、繼承、virtual | struct＋方法＋介面，**沒有繼承** |
| 平行處理 | pthread，很難寫對 | `std::thread` | 語言內建 goroutine 與 channel |
| 編譯 | 需要 Makefile 管理多檔 | 同左 | `go build` 一個指令搞定 |
| 典型用途 | 韌體、作業系統 | 遊戲、模擬、高效能運算 | 後端服務、雲端基礎設施、命令列工具 |

💡 **比喻**：C 像手動排檔車，什麼都能控制但也很容易熄火；C++ 像加了一大堆進階功能的手排車；Go 像自排車，能調的東西少一點，但大多數人上路就能開得又快又穩。

## 安裝與執行

- 自己的電腦：到 <https://go.dev/dl/> 下載安裝，完成後在終端機輸入 `go version` 確認。
- Colab：開啟本章筆記本，執行第一格就會自動安裝。

```bash
go run ./ch00-hello/examples/hello      # 編譯並立刻執行
go build -o hello ./ch00-hello/examples/hello   # 只編譯，產生執行檔
go fmt ./...                            # 自動排版（全世界的 Go 程式長得都一樣）
go test ./ch00-hello/...                # 執行測試
```

## 第一個 Go 程式

**C**
```c
#include <stdio.h>
int main(void) {
    printf("Hello, 資工系!\n");
    return 0;
}
```

**C++**
```cpp
#include <iostream>
using namespace std;
int main() {
    cout << "Hello, 資工系!" << endl;
    return 0;
}
```

**Go**（[examples/hello/main.go](examples/hello/main.go)）
```go
package main

import "fmt"

func main() {
	fmt.Println("Hello, 資工系!")
}
```

| 觀念 | C／C++ | Go |
|---|---|---|
| 引入函式庫 | `#include <stdio.h>`（把整個標頭檔貼進來） | `import "fmt"`（匯入套件，沒用到會**編譯錯誤**） |
| 程式進入點 | `int main(void)`，要 `return 0` | `func main()`，不回傳值 |
| 敘述結尾 | 一定要 `;` | 不用寫 `;`（編譯器自動補） |
| 大括號 | 放哪一行都可以 | `{` **必須**跟在同一行尾端 |
| 中文字串 | 看編碼，Windows 常變亂碼 | 原始碼一律 UTF-8，中文直接用 |

## 套件（package）與模組（module）

- 每個 `.go` 檔第一行都是 `package 名稱`。要能執行的程式必須是 `package main`，而且要有 `func main()`。
- 同一個資料夾＝同一個套件。不用寫標頭檔，同套件的函式彼此直接看得到。
- 整個專案是一個**模組**，由根目錄的 `go.mod` 定義。本專案的模組名稱是 `github.com/ccwu0918/go-programming`。

| C／C++ | Go |
|---|---|
| `.h` 標頭檔＋`.c` 實作檔 | 只有 `.go` 檔 |
| Makefile | `go build`、`go run` |
| `static` 函式（只在本檔可見） | 名稱**小寫開頭**＝只在本套件可見 |
| 標頭檔裡宣告的函式（對外公開） | 名稱**大寫開頭**＝對外公開（匯出） |

## 🔍 找錯誤

這段程式有幾個地方無法編譯？（提示：用 C 的眼光看可能都沒問題）

```go
package main

import (
	"fmt"
	"math"
)

func main()
{
	fmt.Println("Hello")
}
```

<details><summary>✅ 解答</summary>

1. `import "math"` 沒有用到 → Go 規定匯入了就一定要用，否則編譯失敗。
2. `{` 換行了 → Go 會在 `func main()` 後面自動補分號，變成語法錯誤。`{` 必須跟 `func main()` 同一行。
共兩處。如果你以為 `fmt.Println(...)` 少了分號，那是 C 的習慣 —— Go 不用寫。

💡 就像電路板上多焊了一顆沒接線的電阻：C 編譯器會放過你，Go 會直接退件。
</details>

## 📝 練習

打開 [exercises/exercises.go](exercises/exercises.go)，完成 `Greeting` 函式，然後執行：

```bash
go test ./ch00-hello/...
```

看到 `ok` 就代表通過。
