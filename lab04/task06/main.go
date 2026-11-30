package main

import (
	"fmt"
)

// main — обратный порядок.
func main() {
	var n int
	if _, e := fmt.Scan(&n); e != nil || n < 0 || n > 100000 {
		return
	}
	a := make([]int, n)
	for i := range a {
		if _, e := fmt.Scan(&a[i]); e != nil {
			return
		}
	}
	for i := len(a) - 1; i >= 0; i-- {
		fmt.Println(a[i])
	}
}
