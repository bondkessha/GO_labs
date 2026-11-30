package stringutils

import "testing"

func TestReverse(t *testing.T) {
	for input, want := range map[string]string{"": "", "Go": "oG", "Привет": "тевирП"} {
		if got := Reverse(input); got != want {
			t.Errorf("%q: %q != %q", input, got, want)
		}
	}
}
