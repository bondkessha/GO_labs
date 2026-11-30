package main

import (
	"fmt"
	"unicode/utf8"
)

// main — самая длинная строка.
func main() {
	s := []string{"Go", "Программирование", "Код"}
	longest := ""
	for _, v := range s {
		if utf8.RuneCountInString(v) > utf8.RuneCountInString(longest) {
			longest = v
		}
	}
	fmt.Println(longest)
}
