# go-programming：給 C／C++ 學過的人的 Go 語言教材

國立金門大學 資訊工程學系 程式設計課程延伸教材。已經學過 C 和 C++ 的同學，可以用這份教材在幾週內轉換到 Go：每個主題都用「C 怎麼寫、C++ 怎麼寫、Go 怎麼寫」對照講解，範例取材自硬體與工程情境（位元運算、暫存器、訊號取樣、電路計算、資料記錄……），每章都有自動測試的練習題。

- **作者**：吳佳駿 教授（國立金門大學 資訊工程學系）
- **使用對象**：已修過 C 與 C++ 程式設計的資工系學生（C／C++ 教材可參考 [FS712-C](https://github.com/ccwu0918/FS712-C)、[F0713-CPlusPlus](https://github.com/ccwu0918/F0713-CPlusPlus)）；或任何會 C／C++、想學 Go 的人
- **Go 版本**：1.22 以上

## 章節

| 章 | 主題 | 對應的 C／C++ 觀念 | Colab |
|---|---|---|---|
| [00](ch00-hello) | 環境與第一個程式 | `#include`、`main`、Makefile | [![Open In Colab](https://colab.research.google.com/assets/colab-badge.svg)](https://colab.research.google.com/github/ccwu0918/go-programming/blob/main/notebooks/ch00-hello.ipynb) |
| [01](ch01-types-operators) | 變數、型態、運算子、位元運算 | 隱式轉型、整數除法、`~` 與 `&~` | [![Open In Colab](https://colab.research.google.com/assets/colab-badge.svg)](https://colab.research.google.com/github/ccwu0918/go-programming/blob/main/notebooks/ch01-types-operators.ipynb) |
| [02](ch02-input-output) | 格式化輸出與輸入 | `printf`／`scanf`、`cout`／`cin` | [![Open In Colab](https://colab.research.google.com/assets/colab-badge.svg)](https://colab.research.google.com/github/ccwu0918/go-programming/blob/main/notebooks/ch02-input-output.ipynb) |
| [03](ch03-control-flow) | 流程控制 | switch 穿透、`while`／`do-while` | [![Open In Colab](https://colab.research.google.com/assets/colab-badge.svg)](https://colab.research.google.com/github/ccwu0918/go-programming/blob/main/notebooks/ch03-control-flow.ipynb) |
| [04](ch04-collections) | 陣列、切片、map、字串 | 陣列越界、`vector`、`std::map`、`char[]` | [![Open In Colab](https://colab.research.google.com/assets/colab-badge.svg)](https://colab.research.google.com/github/ccwu0918/go-programming/blob/main/notebooks/ch04-collections.ipynb) |
| [05](ch05-functions) | 函式、多回傳值、error、閉包 | 錯誤碼、預設參數、函式多載 | [![Open In Colab](https://colab.research.google.com/assets/colab-badge.svg)](https://colab.research.google.com/github/ccwu0918/go-programming/blob/main/notebooks/ch05-functions.ipynb) |
| [06](ch06-pointers-memory) | 指標與記憶體 | 指標運算、`malloc`／`free`、參考 | [![Open In Colab](https://colab.research.google.com/assets/colab-badge.svg)](https://colab.research.google.com/github/ccwu0918/go-programming/blob/main/notebooks/ch06-pointers-memory.ipynb) |
| [07](ch07-structs-methods) | struct 與方法 | `class`、建構子、`private`／`public` | [![Open In Colab](https://colab.research.google.com/assets/colab-badge.svg)](https://colab.research.google.com/github/ccwu0918/go-programming/blob/main/notebooks/ch07-structs-methods.ipynb) |
| [08](ch08-interfaces) | 組合與介面 | 繼承、`virtual`、抽象類別 | [![Open In Colab](https://colab.research.google.com/assets/colab-badge.svg)](https://colab.research.google.com/github/ccwu0918/go-programming/blob/main/notebooks/ch08-interfaces.ipynb) |
| [09](ch09-errors-files) | 錯誤處理與檔案 | `errno`、例外、`fopen`／`fstream` | [![Open In Colab](https://colab.research.google.com/assets/colab-badge.svg)](https://colab.research.google.com/github/ccwu0918/go-programming/blob/main/notebooks/ch09-errors-files.ipynb) |
| [10](ch10-project-rlc) | 綜合專題：RLC 電路分析器 | 運算子多載、`std::complex` | [![Open In Colab](https://colab.research.google.com/assets/colab-badge.svg)](https://colab.research.google.com/github/ccwu0918/go-programming/blob/main/notebooks/ch10-project-rlc.ipynb) |
| [11](ch11-concurrency) | （進階）goroutine 與 channel | pthread、`std::thread`、mutex | [![Open In Colab](https://colab.research.google.com/assets/colab-badge.svg)](https://colab.research.google.com/github/ccwu0918/go-programming/blob/main/notebooks/ch11-concurrency.ipynb) |

每章資料夾都有：

```
chXX-主題/
├── README.md         # 講義：C／C++／Go 對照、範例說明、🔍 找錯誤小測驗
├── examples/         # 可執行的範例程式，go run ./chXX-主題/examples/名稱
└── exercises/
    ├── exercises.go  # 練習題（學生作答處）
    ├── solution.go   # 參考解答（以 build tag 隔開，平常不會被編譯）
    └── *_test.go     # 自動測試
```

## 怎麼使用

**方法一：Colab（不用安裝任何東西）**
點上表的「Open In Colab」，先「在雲端硬碟中儲存複本」，執行第一格安裝 Go，之後就能直接修改、執行範例與練習。

**方法二：自己的電腦**

```bash
# 先到 https://go.dev/dl/ 安裝 Go 1.22 以上
git clone https://github.com/ccwu0918/go-programming.git
cd go-programming

go run ./ch03-control-flow/examples/colorcode   # 執行範例
go test ./ch03-control-flow/...                 # 檢查練習（還沒寫完會顯示 FAIL）
go test -tags solution ./...                    # 用參考解答跑全部測試
```

練習題的作答檔 `exercises.go` 開頭有 `//go:build !solution`，參考解答 `solution.go` 開頭有 `//go:build solution`，兩者不會同時被編譯。平常執行 `go test` 測的是你的答案；加上 `-tags solution` 才會改用參考解答。

## 給教師：搭配 GitHub Classroom

1. 以本專案為範本建立作業範本前，先刪除參考解答：`find . -name solution.go -delete`。
2. 自動評分指令使用 `go test ./chXX-主題/...`（第 11 章請加 `-race`）。
3. Colab 筆記本是由 `python3 tools/gen_notebooks.py` 根據各章 README 與程式碼產生的，修改教材後重新執行即可同步。

## 回報問題與參與改進

發現錯字、程式跑不動或說明不清楚，歡迎到 [Issues](https://github.com/ccwu0918/go-programming/issues) 回報，或 fork 後送 Pull Request。送 PR 前請先確認：

```bash
gofmt -l .                    # 不應該列出任何檔案
go vet ./...
go test -tags solution ./...
```

## 授權

本專案全部內容（講義、範例、練習題、測試與筆記本）以 [MIT License](LICENSE) 釋出，© 2026 吳佳駿。
