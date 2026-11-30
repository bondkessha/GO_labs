package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"time"
)

func main() {
	c, e := net.DialTimeout("tcp", "localhost:9000", 5*time.Second)
	if e != nil {
		panic(e)
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(15 * time.Second))
	fmt.Print("Message: ")
	s := bufio.NewScanner(os.Stdin)
	if s.Scan() {
		fmt.Fprintln(c, s.Text())
		r, e := bufio.NewReader(c).ReadString('\n')
		if e != nil {
			panic(e)
		}
		fmt.Print(r)
	}
}
