package main

import (
	"fmt"
)

// main — чётность.
func main() {
	var n int
	if _, err := fmt.Scan(&n); err != nil {
		return
	}
	if n%2 == 0 {
		fmt.Println("Чётное")
	} else {
		fmt.Println("Нечётное")
	}
}
