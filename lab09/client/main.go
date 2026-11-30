package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	s := bufio.NewScanner(os.Stdin)
	ask := func(p string) string {
		fmt.Print(p)
		if !s.Scan() {
			os.Exit(0)
		}
		return strings.TrimSpace(s.Text())
	}
	client := &http.Client{Timeout: 5 * time.Second}
	token := ""
	request := func(method, path string, data any) []byte {
		b, _ := json.Marshal(data)
		r, e := http.NewRequest(method, "http://localhost:8083"+path, bytes.NewReader(b))
		if e != nil {
			fmt.Println(e)
			return nil
		}
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Authorization", "Bearer "+token)
		res, e := client.Do(r)
		if e != nil {
			fmt.Println(e)
			return nil
		}
		defer res.Body.Close()
		body, e := io.ReadAll(res.Body)
		if e != nil || res.StatusCode >= 400 {
			fmt.Println(res.Status, string(body))
			return nil
		}
		return body
	}
	b := request("POST", "/login", map[string]string{"username": ask("Login: "), "password": ask("Password: ")})
	var login map[string]string
	json.Unmarshal(b, &login)
	token = login["token"]
	if token == "" {
		return
	}
	for {
		choice := ask("1 list, 2 get, 3 add, 4 update, 5 delete, 0 exit: ")
		switch choice {
		case "0":
			return
		case "1":
			b = request("GET", "/users", nil)
		case "2":
			b = request("GET", "/users/"+ask("ID: "), nil)
		case "3", "4":
			id := "0"
			if choice == "4" {
				id = ask("ID: ")
				if id == "0" || id == "" {
					fmt.Println("Invalid ID")
					continue
				}
			}
			name := ask("Name: ")
			age, e := strconv.Atoi(ask("Age: "))
			if e != nil {
				fmt.Println("Invalid age")
				continue
			}
			method, path := "POST", "/users"
			if id != "0" {
				method, path = "PUT", path+"/"+id
			}
			b = request(method, path, map[string]any{"name": name, "age": age})
		case "5":
			b = request("DELETE", "/users/"+ask("ID: "), nil)
		default:
			continue
		}
		var out bytes.Buffer
		if json.Indent(&out, b, "", "  ") == nil {
			fmt.Println(out.String())
		}
	}
}
