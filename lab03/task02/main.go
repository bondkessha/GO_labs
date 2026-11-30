package main

import (
	"fmt"
	"golabs/lab03/mathutils"
)

// main — факториал с вводом.
func main() {
	var n int
	if _, e := fmt.Scan(&n); e != nil || n < 0 || n > 10000 {
		fmt.Println("Некорректное число")
		return
	}
	fmt.Println(mathutils.Factorial(n))
}
