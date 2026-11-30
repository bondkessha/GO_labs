package main

import (
	"fmt"
)

type Stringer interface{ String() string }
type Book struct{ title, author string }

func (b Book) String() string {
	return b.title + " — " + b.author
}

// main — интерфейс stringer.
func main() {
	var b Stringer = Book{"Go", "Автор"}
	fmt.Println(b.String())
}
