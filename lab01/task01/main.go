package main

import (
	"fmt"
	"time"
)

// main — текущая дата и время.
func main() {
	fmt.Println(time.Now().Format("02.01.2006 15:04:05"))
}
