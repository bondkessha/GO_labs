package main

import (
	"bufio"
	"fmt"
	"golabs/lab03/stringutils"
	"os"
	"sync"
)

// main — пул воркеров.
func main() {
	var n int
	fmt.Print("Количество воркеров: ")
	if _, e := fmt.Scan(&n); e != nil || n < 1 || n > 100 {
		return
	}
	f, e := os.Open("lab06/task06/input.txt")
	if e != nil {
		fmt.Println(e)
		return
	}
	defer f.Close()
	jobs := make(chan string)
	results := make(chan string)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for s := range jobs {
				results <- stringutils.Reverse(s)
			}
		}()
	}
	go func() {
		defer close(jobs)
		s := bufio.NewScanner(f)
		for s.Scan() {
			jobs <- s.Text()
		}
		if s.Err() != nil {
			fmt.Println(s.Err())
		}
	}()
	go func() {
		wg.Wait()
		close(results)
	}()
	for s := range results {
		fmt.Println(s)
	}
}
