package main

import (
	"fmt"
)

func sign(n int) string {
	if n > 0 {
		return "Positive"
	}
	if n < 0 {
		return "Negative"
	}
	return "Zero"
}

// main — знак числа.
func main() {
	fmt.Println(sign(-1), sign(0), sign(1))
}
