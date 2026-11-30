package main

import (
	"fmt"
)

// main — срез.
func main() {
	a := [5]int{1, 2, 3, 4, 5}
	s := a[:]
	s = append(s, 6)
	s = append(s[:2], s[3:]...)
	fmt.Println(s)
}
