package main

import (
	"fmt"
)

// main — сумма чисел.
func main() {
	var n, v, sum int
	fmt.Print("Количество чисел: ")
	if _, e := fmt.Scan(&n); e != nil || n < 0 {
		return
	}
	for i := 0; i < n; i++ {
		if _, e := fmt.Scan(&v); e != nil {
			return
		}
		sum += v
	}
	fmt.Println(sum)
}
