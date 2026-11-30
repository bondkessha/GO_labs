package main

import (
	"bufio"
	"crypto/md5"
	"crypto/sha256"
	"crypto/sha512"
	"fmt"
	"os"
	"strings"
)

func main() {
	s := bufio.NewScanner(os.Stdin)
	ask := func(p string) string {
		fmt.Print(p)
		s.Scan()
		return s.Text()
	}
	alg := ask("md5/sha256/sha512: ")
	data := []byte(ask("Text: "))
	var h string
	switch alg {
	case "md5":
		h = fmt.Sprintf("%x", md5.Sum(data))
	case "sha256":
		h = fmt.Sprintf("%x", sha256.Sum256(data))
	case "sha512":
		h = fmt.Sprintf("%x", sha512.Sum512(data))
	default:
		fmt.Println("Unknown algorithm")
		return
	}
	fmt.Println(h)
	fmt.Println("Match:", strings.EqualFold(h, ask("Expected hash: ")))
}
