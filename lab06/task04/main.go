package main

import (
	"flag"
	"fmt"
	"sync"
)

// main — мьютекс.
func main() {
	unsafe := flag.Bool("unsafe", false, "Отключить мьютекс")
	flag.Parse()
	var mu sync.Mutex
	var wg sync.WaitGroup
	counter := 0
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 10000; j++ {
				if !*unsafe {
					mu.Lock()
				}
				counter++
				if !*unsafe {
					mu.Unlock()
				}
			}
		}()
	}
	wg.Wait()
	fmt.Println(counter)
}
