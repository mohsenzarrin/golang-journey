package main

import "fmt"

func summerize(numbers ...int) int {
	sum := 0
	for _, n := range numbers {
		sum += n
	}
	return sum
}
func main() {
	arr1 := []int{1123, 20, 3, 54, 6}
	arr2 := []int{303, 23, 43, 2234}
	arr2 = append(arr1, arr2...)
	sum := summerize(arr2...)
	fmt.Println("sum:", sum)
}
