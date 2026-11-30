package main

import (
	"fmt"
	"math"
)

type Shape interface{ Area() float64 }
type Rectangle struct{ width, height float64 }

func (r Rectangle) Area() float64 {
	return r.width * r.height
}

type Circle struct{ radius float64 }

func (c Circle) Area() float64 {
	return math.Pi * c.radius * c.radius
}
func printAreas(shapes []Shape) {
	for _, v := range shapes {
		fmt.Println(v.Area())
	}
}

// main — срез интерфейсов.
func main() {
	printAreas([]Shape{Rectangle{3, 4}, Circle{2}})
}
