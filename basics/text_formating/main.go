package main

import "fmt"

func newStringBySprintF(msg string, left, right rune) string {
	return fmt.Sprintf("%c%v%c", left, msg, right)
}
func main() {
	fmt.Printf("%v,%v", "hi this is Someone", "ok\n")
	fmt.Printf("%v%c%v%c%v", "double quote \" LOVE \" and", '(', "LOVE", ')', "\n")

	newString := newStringBySprintF("log something ... ", '(', ')')
	fmt.Println(newString)
}
