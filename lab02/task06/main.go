package main

import (
	"fmt"
)

func average(a, b int) float64 {
	return (float64(a) + float64(b)) / 2
}

// main — среднее двух целых.
func main() {
	fmt.Println(average(3, 4))
}
