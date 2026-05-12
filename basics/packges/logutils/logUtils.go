package logutils

import "fmt"

func Log(msg string, left, right rune) {
	fmt.Printf("%c%v%c\n", left, msg, right)
}
