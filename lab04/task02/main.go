package main

import (
	"fmt"
)

func average(m map[string]int) float64 {
	if len(m) == 0 {
		return 0
	}
	sum := 0
	for _, v := range m {
		sum += v
	}
	return float64(sum) / float64(len(m))
}

// main — средний возраст.
func main() {
	fmt.Println(average(map[string]int{"Анна": 20, "Иван": 21}))
}
