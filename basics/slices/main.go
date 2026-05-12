package main

import (
	"fmt"
)

var (
	arrays = make([]int, 10)
)

func iterateSlice(slice []int) {
	for c, v := range slice {
		fmt.Println("slice[", c, "] value :", v)
	}
}

func printFacultyDepartmentName(title string, names []string) {
	fmt.Println("........", title, "..........")
	for _, v := range names {
		fmt.Println("Department ", v)
	}
}
func main() {
	arr := []int{1, 2, 34, 5}
	arr2 := []int{1, 2, 34, 5, 33, 12}
	arr3 := append(arr, arr2...)
	iterateSlice(arr3)

	facultyDepartment := []string{"Computer Sience", "Math", "Physic", "AI", "Network"}
	printFacultyDepartmentName("These are our departments - part 1", facultyDepartment)
	facultyDepartment = append(facultyDepartment, "Sport")
	printFacultyDepartmentName("These are our departments - part 2", facultyDepartment)
	facultyDepartment = facultyDepartment[:len(facultyDepartment)-2]
	printFacultyDepartmentName("These are our departments - part 3", facultyDepartment)
	facultyDepartment = facultyDepartment[0:1]
	printFacultyDepartmentName("These are our departments - part 4", facultyDepartment)

	computerPiece := make([]string, 4)
	computerPiece[0] = "RAM"
	computerPiece[1] = "CPU"
	computerPiece[2] = "MOTHER BOARD"
	computerPiece[3] = "GRAPHIC"
	printFacultyDepartmentName("Computer Pieces are :", computerPiece)
	computerPiece = append(computerPiece, "KEYBOARD", "MOUSE")
	printFacultyDepartmentName("Computer Pieces are :", computerPiece)
	computerPiece = computerPiece[2:]
	printFacultyDepartmentName("Computer Pieces are :", computerPiece)

}
