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

// main — структура person.
func main() {
	Person{"Иван", 20}.Info()
}
