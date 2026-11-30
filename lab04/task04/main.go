package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// main — верхний регистр.
func main() {
	s := bufio.NewScanner(os.Stdin)
	if s.Scan() {
		fmt.Println(strings.ToUpper(s.Text()))
	}
}
