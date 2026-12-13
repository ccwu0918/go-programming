package exercises

import "testing"

func TestFormatReading(t *testing.T) {
	cases := []struct {
		name  string
		value float64
		unit  string
		want  string
	}{
		{"電壓", 3.3, "V", "電壓: 3.30 V"},
		{"電流", 0.0125, "A", "電流: 0.01 A"},
		{"溫度", -40, "°C", "溫度: -40.00 °C"},
	}
	for _, c := range cases {
		if got := FormatReading(c.name, c.value, c.unit); got != c.want {
			t.Errorf("FormatReading(%q, %v, %q) = %q，應該是 %q", c.name, c.value, c.unit, got, c.want)
		}
	}
}

func TestParseVR(t *testing.T) {
	v, r, err := ParseVR("12 470")
	if err != nil || v != 12 || r != 470 {
		t.Errorf(`ParseVR("12 470") = (%v, %v, %v)，應該是 (12, 470, nil)`, v, r, err)
	}
	v, r, err = ParseVR("  3.3   1e3 ")
	if err != nil || v != 3.3 || r != 1000 {
		t.Errorf(`ParseVR("  3.3   1e3 ") = (%v, %v, %v)，應該是 (3.3, 1000, nil)`, v, r, err)
	}
	for _, bad := range []string{"12", "abc 1", "", "5 0", "5 -10"} {
		if _, _, err := ParseVR(bad); err == nil {
			t.Errorf("ParseVR(%q) 應該回傳 error", bad)
		}
	}
}
