package main

import (
	"fmt"
	go_say_hello "github.com/RIOKOWI/go-say-hello/v2"
)

func main() {
	fmt.Println(go_say_hello.SayHello("bob"));

	// PS C:\Users\owi\pzn-belajar-golang-modules> go run main.go
	// Hello bob
}