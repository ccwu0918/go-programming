//go:build !solution

package exercises

// NewMotor 建立一台名為 name、最高轉速 maxRPM 的馬達，初始為停止、轉速 0。
func NewMotor(name string, maxRPM int) *Motor {
	// TODO
	return nil
}

// Start 啟動馬達。
func (m *Motor) Start() {
	// TODO
}

// Stop 停止馬達，並把轉速歸零。
func (m *Motor) Stop() {
	// TODO
}

// Running 回傳馬達是否運轉中。
func (m *Motor) Running() bool {
	// TODO
	return false
}

// SetRPM 設定轉速。下列情況回傳非 nil 的 error，而且不改變轉速：
//   - 馬達尚未啟動
//   - r < 0 或 r > maxRPM
func (m *Motor) SetRPM(r int) error {
	// TODO
	return nil
}

// RPM 回傳目前轉速。
func (m *Motor) RPM() int {
	// TODO
	return -1
}

// String 回傳 "<name>: <rpm>/<maxRPM> rpm"，例如 "主軸: 1500/3000 rpm"。
func (m *Motor) String() string {
	// TODO
	return ""
}
