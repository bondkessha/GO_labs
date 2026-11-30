package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"flag"
	"fmt"
	"os"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}
func main() {
	mode := flag.String("mode", "generate", "generate/sign/verify")
	msg := flag.String("message", "Hello", "message")
	flag.Parse()
	switch *mode {
	case "generate":
		pub, priv, e := ed25519.GenerateKey(rand.Reader)
		check(e)
		a, e := x509.MarshalPKCS8PrivateKey(priv)
		check(e)
		b, e := x509.MarshalPKIXPublicKey(pub)
		check(e)
		check(os.WriteFile("private.pem", pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: a}), 0600))
		check(os.WriteFile("public.pem", pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: b}), 0644))
	case "sign":
		b, e := os.ReadFile("private.pem")
		check(e)
		p, _ := pem.Decode(b)
		if p == nil {
			panic("invalid PEM")
		}
		k, e := x509.ParsePKCS8PrivateKey(p.Bytes)
		check(e)
		check(os.WriteFile("signature.bin", ed25519.Sign(k.(ed25519.PrivateKey), []byte(*msg)), 0644))
	case "verify":
		b, e := os.ReadFile("public.pem")
		check(e)
		p, _ := pem.Decode(b)
		if p == nil {
			panic("invalid PEM")
		}
		k, e := x509.ParsePKIXPublicKey(p.Bytes)
		check(e)
		sig, e := os.ReadFile("signature.bin")
		check(e)
		fmt.Println("Valid:", ed25519.Verify(k.(ed25519.PublicKey), []byte(*msg), sig))
	}
}
