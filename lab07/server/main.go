package main

import (
	"bufio"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"sync"
	"time"
)

func main() {
	addr := flag.String("addr", "localhost:9000", "TCP address")
	sequential := flag.Bool("sequential", false, "one client at a time")
	flag.Parse()
	l, err := net.Listen("tcp", *addr)
	if err != nil {
		panic(err)
	}
	defer l.Close()
	var wg sync.WaitGroup
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	defer signal.Stop(stop)
	go func() {
		<-stop
		l.Close()
	}()
	fmt.Println("TCP server", *addr)
	for {
		c, err := l.Accept()
		if err != nil {
			break
		}
		wg.Add(1)
		handle := func(c net.Conn) {
			defer wg.Done()
			defer c.Close()
			c.SetDeadline(time.Now().Add(10 * time.Second))
			s := bufio.NewScanner(c)
			if s.Scan() {
				fmt.Println(s.Text())
				fmt.Fprintln(c, "Received:", s.Text())
			}
		}
		if *sequential {
			handle(c)
		} else {
			go handle(c)
		}
	}
	wg.Wait()
}
