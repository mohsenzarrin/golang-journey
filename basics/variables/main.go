package main

import "fmt"

func main() {
	var myName = "mohsen"
	fmt.Println("your name is:", myName)
	secondName := "none"
	fmt.Println("your name is:", secondName)

	fatherName, address := "father", "Tehran"
	fmt.Println("your father name is:", fatherName, " and address is:", address)
	var yourAge int
	fmt.Println("your age is:", yourAge)

	var (
		programmingLanguageName = "go"
		levelTye                = "Junior"
	)
	fmt.Println("programming language name :", programmingLanguageName, "levle type :", levelTye)

	var (
		bachlorDegreeFacultyName = 'A'
		masterDegreeFacultyName  = 'D' /// literal single assignment
	)
	fmt.Println("bachelor degree faculty name :", bachlorDegreeFacultyName, " master degree faculty name :", masterDegreeFacultyName)

	birthYear, aged := 1986, 39
	fmt.Println("birth year :", birthYear, " ,aged :", aged)

}
