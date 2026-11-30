package main

import (
	"fmt"
	"math/rand"
)

// main — select.
func main() {
	numbers := make(chan int)
	input := make(chan int)
	messages := make(chan string)
	go func() {
		defer close(numbers)
		defer close(input)
		for i := 0; i < 10; i++ {
			n := rand.Intn(100)
			numbers <- n
			input <- n
		}
	}()
	go func() {
		defer close(messages)
		for n := range input {
			messages <- fmt.Sprintf("%d: остаток %d", n, n%2)
		}
	}()
	for numbers != nil || messages != nil {
		select {
		case n, ok := <-numbers:
			if !ok {
				numbers = nil
			} else {
				fmt.Println(n)
			}
		case m, ok := <-messages:
			if !ok {
				messages = nil
			} else {
				fmt.Println(m)
			}
		}
	}
}
