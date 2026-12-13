//go:build solution

package exercises

import (
	"errors"
	"fmt"
)

// NewMotor 建立一台馬達。
func NewMotor(name string, maxRPM int) *Motor {
	return &Motor{name: name, maxRPM: maxRPM}
}

// Start 啟動馬達。
func (m *Motor) Start() { m.running = true }

// Stop 停止馬達並把轉速歸零。
func (m *Motor) Stop() {
	m.running = false
	m.rpm = 0
}

// Running 回傳馬達是否運轉中。
func (m *Motor) Running() bool { return m.running }

// SetRPM 設定轉速。
func (m *Motor) SetRPM(r int) error {
	if !m.running {
		return errors.New("馬達尚未啟動")
	}
	if r < 0 || r > m.maxRPM {
		return fmt.Errorf("轉速 %d 超出範圍 0~%d", r, m.maxRPM)
	}
	m.rpm = r
	return nil
}

// RPM 回傳目前轉速。
func (m *Motor) RPM() int { return m.rpm }

// String 回傳 "<name>: <rpm>/<maxRPM> rpm"。
func (m *Motor) String() string {
	return fmt.Sprintf("%s: %d/%d rpm", m.name, m.rpm, m.maxRPM)
}
