package main

import (
	"errors"
	"fmt"
)

var (
	homeStuff = make([]string, 1)
)

func printArrays(arr []string) error {
	if len(arr) == 0 {
		return errors.New("arrays is empty")
	}
	for c, v := range arr {
		fmt.Println(c, "=", v)
	}
	return nil

}
func printSecondPart(arr []string) {
	for _, element := range arr {
		fmt.Println("element : ", element)
		for _, ch := range element {
			fmt.Printf(" %q\n", ch)
		}
	}
}
func main() {
	result := printArrays(homeStuff)
	streetNames := []string{}
	if result != nil {
		fmt.Println("there is error :", result)
	}
	result = printArrays(streetNames)
	if result != nil {
		fmt.Println("there is error :", result)
	}
	homeStuff = append(homeStuff, "Table", "Spoon", "Chair", "Table", "Referegrator")
	printArrays(homeStuff)

	printSecondPart(homeStuff)

}
