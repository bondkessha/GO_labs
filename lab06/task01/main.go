package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// main — три горутины.
func main() {
	var wg sync.WaitGroup
	for _, f := range []func(){func() {
		v := 1
		for i := 1; i <= 5; i++ {
			v *= i
			time.Sleep(50 * time.Millisecond)
		}
		fmt.Println("Факториал", v)
	}, func() {
		for i := 0; i < 5; i++ {
			fmt.Println(rand.Intn(100))
			time.Sleep(50 * time.Millisecond)
		}
	}, func() {
		s := 0
		for i := 1; i <= 10; i++ {
			s += i
			time.Sleep(25 * time.Millisecond)
		}
		fmt.Println("Сумма", s)
	}} {
		wg.Add(1)
		go func(f func()) {
			defer wg.Done()
			f()
		}(f)
	}
	wg.Wait()
}
