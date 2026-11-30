package main

import (
	"fmt"
	"sync"
)

// main — канал фибоначчи.
func main() {
	ch := make(chan int)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer close(ch)
		a, b := 0, 1
		for i := 0; i < 10; i++ {
			ch <- a
			a, b = b, a+b
		}
	}()
	go func() {
		defer wg.Done()
		for n := range ch {
			fmt.Println(n)
		}
	}()
	wg.Wait()
}
