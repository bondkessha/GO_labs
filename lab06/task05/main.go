package main

import (
	"fmt"
	"sync"
)

type Request struct {
	a, b  float64
	op    string
	reply chan string
}

func calculate(r Request) string {
	switch r.op {
	case "+":
		return fmt.Sprint(r.a + r.b)
	case "-":
		return fmt.Sprint(r.a - r.b)
	case "*":
		return fmt.Sprint(r.a * r.b)
	case "/":
		if r.b != 0 {
			return fmt.Sprint(r.a / r.b)
		}
	}
	return "Ошибка"
}

// main — калькулятор.
func main() {
	jobs := make(chan Request)
	var workers, clients sync.WaitGroup
	for i := 0; i < 3; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for r := range jobs {
				r.reply <- calculate(r)
			}
		}()
	}
	for _, op := range []string{"+", "-", "*", "/"} {
		clients.Add(1)
		go func(op string) {
			defer clients.Done()
			reply := make(chan string)
			jobs <- Request{12, 3, op, reply}
			fmt.Println(op, <-reply)
		}(op)
	}
	clients.Wait()
	close(jobs)
	workers.Wait()
}
