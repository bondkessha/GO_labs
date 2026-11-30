package main

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync"
	"time"
)

var mu sync.Mutex
var clients = map[net.Conn]bool{}

func frame(p []byte) []byte {
	b := []byte{129}
	if len(p) < 126 {
		b = append(b, byte(len(p)))
	} else {
		b = append(b, 126, byte(len(p)>>8), byte(len(p)))
	}
	return append(b, p...)
}
func read(r *bufio.Reader) ([]byte, error) {
	var h [2]byte
	if _, e := io.ReadFull(r, h[:]); e != nil {
		return nil, e
	}
	if h[0] != 129 || h[1]&128 == 0 {
		return nil, fmt.Errorf("unsupported frame")
	}
	n := int(h[1] & 127)
	if n == 126 {
		var x uint16
		if e := binary.Read(r, binary.BigEndian, &x); e != nil {
			return nil, e
		}
		n = int(x)
	} else if n == 127 {
		return nil, fmt.Errorf("too large")
	}
	var mask [4]byte
	if _, e := io.ReadFull(r, mask[:]); e != nil {
		return nil, e
	}
	p := make([]byte, n)
	if _, e := io.ReadFull(r, p); e != nil {
		return nil, e
	}
	for i := range p {
		p[i] ^= mask[i%4]
	}
	return p, nil
}
func ws(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Sec-WebSocket-Key")
	if key == "" || r.Header.Get("Upgrade") != "websocket" {
		http.Error(w, "WebSocket required", 400)
		return
	}
	c, b, e := w.(http.Hijacker).Hijack()
	if e != nil {
		return
	}
	defer c.Close()
	sum := sha1.Sum([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	fmt.Fprintf(b, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\n\r\n", base64.StdEncoding.EncodeToString(sum[:]))
	b.Flush()
	mu.Lock()
	clients[c] = true
	mu.Unlock()
	defer func() {
		mu.Lock()
		delete(clients, c)
		mu.Unlock()
	}()
	for {
		p, e := read(b.Reader)
		if e != nil {
			return
		}
		mu.Lock()
		for peer := range clients {
			peer.SetWriteDeadline(time.Now().Add(time.Second))
			if _, e := peer.Write(frame(p)); e != nil {
				peer.Close()
				delete(clients, peer)
			}
		}
		mu.Unlock()
	}
}
func main() {
	http.HandleFunc("/ws", ws)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<input id="msg"><button onclick="s.send(msg.value);msg.value=''">Send</button><pre id="out"></pre><script>let s=new WebSocket('ws://'+location.host+'/ws');s.onmessage=e=>out.textContent+=e.data+'\n';</script>`)
	})
	panic(http.ListenAndServe("localhost:8081", nil))
}
