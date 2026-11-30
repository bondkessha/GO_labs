package main

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"flag"
	"fmt"
	"os"
	"time"
)

func main() {
	server := flag.Bool("server", false, "server mode")
	flag.Parse()
	role := "client"
	if *server {
		role = "server"
	}
	cert, e := tls.LoadX509KeyPair(role+".crt", role+".key")
	if e != nil {
		panic(e)
	}
	ca, e := os.ReadFile("ca.crt")
	if e != nil {
		panic(e)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(ca) {
		panic("invalid CA")
	}
	cfg := &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12, RootCAs: pool, ServerName: "localhost"}
	if *server {
		cfg.ClientCAs = pool
		cfg.ClientAuth = tls.RequireAndVerifyClientCert
		l, e := tls.Listen("tcp", "localhost:9443", cfg)
		if e != nil {
			panic(e)
		}
		defer l.Close()
		for {
			c, e := l.Accept()
			if e != nil {
				panic(e)
			}
			go func() {
				defer c.Close()
				c.SetDeadline(time.Now().Add(10 * time.Second))
				s := bufio.NewScanner(c)
				if s.Scan() {
					fmt.Println(s.Text())
					fmt.Fprintln(c, "Received:", s.Text())
				}
			}()
		}
	} else {
		c, e := tls.Dial("tcp", "localhost:9443", cfg)
		if e != nil {
			panic(e)
		}
		defer c.Close()
		fmt.Fprintln(c, "Hello TLS")
		s := bufio.NewScanner(c)
		if s.Scan() {
			fmt.Println(s.Text())
		}
	}
}
