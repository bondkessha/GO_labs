package main

import (
	"fmt"
	"unicode/utf8"
)

func length(s string) int {
	return utf8.RuneCountInString(s)
}

// main — длина строки.
func main() {
	fmt.Println(length("Привет"))
}
