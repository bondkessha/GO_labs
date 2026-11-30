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

// main — интерфейс shape.
func main() {
	var a Shape = Rectangle{3, 4}
	var b Shape = Circle{2}
	fmt.Println(a.Area(), b.Area())
}
