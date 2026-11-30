package main

import (
	"fmt"
)

// main — удаление записи.
func main() {
	m := map[string]int{"Анна": 20, "Иван": 21}
	var name string
	fmt.Scan(&name)
	delete(m, name)
	fmt.Println(m)
}
