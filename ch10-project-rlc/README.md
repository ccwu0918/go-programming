# 第 10 章：綜合專題 — 串聯 RLC 電路分析器

> 本章目標：把前面學到的 struct、方法、複數、切片、錯誤處理、檔案輸出串起來，完成一個可以實際用來分析電路的命令列工具。

## 題目

串聯 RLC 電路接上振幅 V、頻率 f 的弦波電源：

```
   ┌──R──L──C──┐
   │           │
  (~) V, f     │
   └───────────┘
```

| 物理量 | 公式 |
|---|---|
| 角頻率 | ω = 2πf |
| 總阻抗 | Z = R + j(ωL − 1/(ωC)) |
| 電流 | I = V / Z（複數，含相位） |
| 諧振頻率 | f₀ = 1 / (2π√(LC)) |
| 品質因數 | Q = (1/R)·√(L/C) |
| 頻寬 | BW = f₀ / Q |

## Go 的複數：取代 C++ 的運算子多載

C++ 的 `std::complex` 靠運算子多載才能寫 `z1 + z2`。Go 沒有運算子多載，但**複數是內建型態**，加減乘除本來就能用：

```go
z := complex(r, w*l-1/(w*c))   // 建立複數
i := v / z                      // 複數除法
mag := cmplx.Abs(i)             // 大小
phase := cmplx.Phase(i)         // 相角（弧度）
real(z), imag(z)                // 取實部、虛部
```

如果需要其他「看起來像數字」的自訂型態（例如向量），Go 的做法是寫方法：`a.Add(b)`。

## 程式架構

```
ch10-project-rlc/
├── rlc/rlc.go              # 電路模型（套件，可以被其他程式匯入）
├── examples/analyzer/      # 命令列工具：分析、頻率掃描、輸出 CSV
└── exercises/              # 練習：自己實作 rlc 的核心計算
```

```bash
go run ./ch10-project-rlc/examples/analyzer
go run ./ch10-project-rlc/examples/analyzer -r 10 -l 0.01 -c 1e-6 -csv sweep.csv
```

`-r`、`-l`、`-c` 這些命令列參數是用標準函式庫的 `flag` 套件做的，取代 C 裡手動解析 `argv`。

## 加分題

1. 把 `sweep.csv` 用 Python（matplotlib）或試算表畫成頻率響應圖，觀察 R 變大時諧振峰怎麼變化。
2. 加一個 `-parallel` 參數，改成分析並聯 RLC。
3. 用第 11 章的 goroutine 同時掃描好幾組 R 值。

## 📝 練習

[exercises/types.go](exercises/types.go) 定義了 `Circuit`。請在 [exercises/exercises.go](exercises/exercises.go) 完成：

- `NewCircuit`：檢查元件值，不合理時回傳 error
- `Impedance`、`ResonantFreq`、`QFactor`、`Current`
- `Sweep`：在對數刻度上掃描頻率

```bash
go test ./ch10-project-rlc/...
```
