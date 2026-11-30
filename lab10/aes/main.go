package main

import (
	"bufio"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
)

func main() {
	s := bufio.NewScanner(os.Stdin)
	ask := func(p string) string {
		fmt.Print(p)
		s.Scan()
		return s.Text()
	}
	mode := ask("encrypt/decrypt: ")
	key := []byte(ask("Key (16, 24 or 32 bytes): "))
	block, e := aes.NewCipher(key)
	if e != nil {
		fmt.Println(e)
		return
	}
	g, e := cipher.NewGCM(block)
	if e != nil {
		panic(e)
	}
	if mode == "encrypt" {
		p := []byte(ask("Text: "))
		nonce := make([]byte, g.NonceSize())
		if _, e = rand.Read(nonce); e != nil {
			panic(e)
		}
		fmt.Println(base64.StdEncoding.EncodeToString(g.Seal(nonce, nonce, p, nil)))
	} else if mode == "decrypt" {
		b, e := base64.StdEncoding.DecodeString(ask("Ciphertext: "))
		if e != nil || len(b) < g.NonceSize() {
			fmt.Println("Invalid ciphertext")
			return
		}
		p, e := g.Open(nil, b[:g.NonceSize()], b[g.NonceSize():], nil)
		if e != nil {
			fmt.Println(e)
			return
		}
		fmt.Println(string(p))
	}
}
