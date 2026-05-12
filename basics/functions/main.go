package main

import (
	"fmt"
)

func add(firstInt, secondInt int) int {
	return firstInt + secondInt
}
func variadicTest(names ...string) (string, string) {
	return names[0], names[1]
}

type Student struct {
	id     int
	name   string
	family string
}

func getNumber() int {
	return 100
}
func double(number int) int {
	return number * number
}
func noName(number int, f func(int) int) int {
	return number + f(number)
}
func setName(name string) {
	fmt.Println(name)
}
func printName(name string) string {
	return name
}
func sumTwoNumber(a, b int) int { return a + b }
func multipleSum(a, b, c int) int {
	return a + b + c
}

func main() {
	fmt.Println("function examples")
	f, s := variadicTest("A", "B", "C", "D")
	fmt.Println("first: ", f, " ,second :", s)

	ff, _ := variadicTest("A", "B", "C", "D")
	fmt.Println("first: ", ff, " ,second :", s)

	var dozen int = double(6)
	addNumber := add(dozen, 10)
	fmt.Println(addNumber)

	sum := sumTwoNumber(sumTwoNumber(1, 10), 99)
	fmt.Println("print two , two : ", sum)
	fmt.Println("00000000000000000")
	sum = noName(1, double)
	fmt.Println("summerize : ", sum)
}
