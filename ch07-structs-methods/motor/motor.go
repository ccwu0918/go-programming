// Package motor 是一個馬達控制器，示範 Go 用 struct、方法與大小寫做到封裝。
package motor

import "fmt"

// count 是套件層級的變數，相當於 C++ 的 static 成員；小寫所以外部看不到。
var count int

// Motor 是馬達控制器。欄位全是小寫，外部套件只能透過方法操作。
type Motor struct {
	name    string
	rpm     int
	maxRPM  int
	running bool
}

// New 建立一台馬達（Go 的建構函式慣例：New 或 NewXxx）。
func New(name string, maxRPM int) *Motor {
	count++
	return &Motor{name: name, maxRPM: maxRPM}
}

// Count 回傳目前建立過幾台馬達。
func Count() int { return count }

// Start 啟動馬達。
func (m *Motor) Start() { m.running = true }

// Stop 停止馬達，轉速歸零。
func (m *Motor) Stop() {
	m.running = false
	m.rpm = 0
}

// SetRPM 設定轉速；馬達未啟動或超出範圍時回傳錯誤。
func (m *Motor) SetRPM(r int) error {
	if !m.running {
		return fmt.Errorf("%s 尚未啟動", m.name)
	}
	if r < 0 || r > m.maxRPM {
		return fmt.Errorf("%s 轉速 %d 超出範圍 0~%d", m.name, r, m.maxRPM)
	}
	m.rpm = r
	return nil
}

// RPM 回傳目前轉速（getter 慣例不加 Get）。
func (m *Motor) RPM() int { return m.rpm }

// String 讓 fmt.Println(m) 印出好讀的格式（相當於 C++ 多載 operator<<）。
func (m *Motor) String() string {
	state := "停止"
	if m.running {
		state = "運轉中"
	}
	return fmt.Sprintf("[%s] %s %d/%d rpm", m.name, state, m.rpm, m.maxRPM)
}
