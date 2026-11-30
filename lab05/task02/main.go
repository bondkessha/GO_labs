package main

import (
	"fmt"
)

type Person struct {
	name string
	age  int
}

func (p Person) Info() {
	fmt.Println(p.name, p.age)
}
func (p *Person) birthday() {
	p.age++
}

// main — день рождения.
func main() {
	p := Person{"Иван", 20}
	p.birthday()
	p.Info()
}
