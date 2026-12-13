package exercises

import "testing"

func TestGreeting(t *testing.T) {
	cases := map[string]string{
		"金門":  "Hello, 金門!",
		"資工系": "Hello, 資工系!",
		"":    "Hello, !",
	}
	for in, want := range cases {
		if got := Greeting(in); got != want {
			t.Errorf("Greeting(%q) = %q，應該是 %q", in, got, want)
		}
	}
}
