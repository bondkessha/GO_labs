package mathutils

import "testing"

func TestFactorial(t *testing.T) {
	for n, want := range map[int]string{0: "1", 1: "1", 5: "120", 10: "3628800"} {
		if got := Factorial(n).String(); got != want {
			t.Errorf("%d: %s != %s", n, got, want)
		}
	}
	if Factorial(-1) != nil {
		t.Fatal("negative input")
	}
}
