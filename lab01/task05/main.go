package main

import (
	"fmt"
)

func calculate(a, b float64) (float64, float64) {
	return a + b, a - b
}

// main — сумма и разность.
func main() {
	fmt.Println(calculate(5.5, 2.3))
}
