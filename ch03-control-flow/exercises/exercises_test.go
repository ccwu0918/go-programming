package exercises

import "testing"

func TestBatteryLevel(t *testing.T) {
	cases := map[float64]string{
		4.2: "滿電", 4.0: "滿電",
		3.99: "正常", 3.7: "正常",
		3.69: "偏低", 3.4: "偏低",
		3.39: "請充電", 2.8: "請充電",
	}
	for v, want := range cases {
		if got := BatteryLevel(v); got != want {
			t.Errorf("BatteryLevel(%v) = %q，應該是 %q", v, got, want)
		}
	}
}

func TestColorDigit(t *testing.T) {
	colors := []string{"黑", "棕", "紅", "橙", "黃", "綠", "藍", "紫", "灰", "白"}
	for want, c := range colors {
		if got := ColorDigit(c); got != want {
			t.Errorf("ColorDigit(%q) = %d，應該是 %d", c, got, want)
		}
	}
	for _, c := range []string{"粉", "", "金"} {
		if got := ColorDigit(c); got != -1 {
			t.Errorf("ColorDigit(%q) = %d，不認識的顏色應該回傳 -1", c, got)
		}
	}
}

func TestIsLeapYear(t *testing.T) {
	cases := map[int]bool{2024: true, 2026: false, 1900: false, 2000: true, 2100: false}
	for y, want := range cases {
		if got := IsLeapYear(y); got != want {
			t.Errorf("IsLeapYear(%d) = %v，應該是 %v", y, got, want)
		}
	}
}

func TestTimeConstantsTo(t *testing.T) {
	cases := []struct {
		percent float64
		want    int
	}{
		{50, 1}, {63, 1}, {64, 2}, {86, 2}, {95, 3}, {98, 4}, {99, 5}, {99.9, 7},
	}
	for _, c := range cases {
		if got := TimeConstantsTo(c.percent); got != c.want {
			t.Errorf("TimeConstantsTo(%v) = %d，應該是 %d", c.percent, got, c.want)
		}
	}
}
