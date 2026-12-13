package exercises

import (
	"fmt"
	"testing"
)

func TestNewMotor(t *testing.T) {
	m := NewMotor("主軸", 3000)
	if m == nil {
		t.Fatal("NewMotor 回傳 nil")
	}
	if m.name != "主軸" || m.maxRPM != 3000 || m.rpm != 0 || m.running {
		t.Errorf("NewMotor 的初始狀態不正確：%+v", *m)
	}
}

func TestStartStop(t *testing.T) {
	m := NewMotor("風扇", 1200)
	if m == nil {
		t.Fatal("NewMotor 回傳 nil")
	}
	m.Start()
	if !m.Running() {
		t.Error("Start 之後 Running() 應該是 true")
	}
	if err := m.SetRPM(800); err != nil {
		t.Fatalf("運轉中設定 800 rpm 不應該出錯：%v", err)
	}
	m.Stop()
	if m.Running() || m.RPM() != 0 {
		t.Errorf("Stop 之後應該停止且轉速為 0，實際 Running=%v RPM=%d", m.Running(), m.RPM())
	}
}

func TestSetRPM(t *testing.T) {
	m := NewMotor("主軸", 3000)
	if m == nil {
		t.Fatal("NewMotor 回傳 nil")
	}
	if err := m.SetRPM(1000); err == nil {
		t.Error("尚未啟動就設定轉速，應該回傳 error")
	}
	m.Start()
	for _, r := range []int{0, 1500, 3000} {
		if err := m.SetRPM(r); err != nil || m.RPM() != r {
			t.Errorf("SetRPM(%d) 後 RPM()=%d err=%v", r, m.RPM(), err)
		}
	}
	for _, r := range []int{-1, 3001} {
		if err := m.SetRPM(r); err == nil {
			t.Errorf("SetRPM(%d) 超出範圍，應該回傳 error", r)
		}
		if m.RPM() != 3000 {
			t.Errorf("SetRPM(%d) 失敗後轉速被改成 %d，應該維持 3000", r, m.RPM())
		}
	}
}

func TestString(t *testing.T) {
	m := NewMotor("主軸", 3000)
	if m == nil {
		t.Fatal("NewMotor 回傳 nil")
	}
	m.Start()
	_ = m.SetRPM(1500)
	if got := fmt.Sprint(m); got != "主軸: 1500/3000 rpm" {
		t.Errorf("fmt.Sprint(m) = %q，應該是 %q", got, "主軸: 1500/3000 rpm")
	}
}
