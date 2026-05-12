package main

import (
	"fmt"
	"sync"
)

var message string
var wg sync.WaitGroup

func updateMessage(msg string, m *sync.Mutex) {
	defer wg.Done()
	fmt.Println("lock")
	m.Lock()
	message = msg
	fmt.Println("message set to ", message)
	m.Unlock()
	fmt.Println("unlock")

}
func main() {
	message = "HELLO"
	wg.Add(3)
	var mux sync.Mutex
	go updateMessage("A", &mux)
	go updateMessage("B", &mux)
	go updateMessage("C", &mux)

	wg.Wait() //wait for response from all go-routine
	fmt.Print(message)
}
