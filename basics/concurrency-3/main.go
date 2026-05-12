package main

import (
	"fmt"
	"sync"
)

func printText(s string, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("word :", s)
}
func main() {
	var wg sync.WaitGroup
	wordList := []string{"a", "b", "c", "d", "e"}
	wg.Add(len(wordList))
	for _, w := range wordList {
		go printText(w, &wg)
	}
	wg.Wait()
	fmt.Println("end of list")

}
