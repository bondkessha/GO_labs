package main

import (
	"fmt"
)

type Rectangle struct{ Width, Height float64 }

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

// main — площадь прямоугольника.
func main() {
	fmt.Println(Rectangle{3, 4}.Area())
}
