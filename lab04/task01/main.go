package main

import (
	"fmt"
)

// main — карта возрастов.
func main() {
	m := map[string]int{"Анна": 20, "Иван": 21}
	m["Олег"] = 22
	for k, v := range m {
		fmt.Println(k, v)
	}
}
