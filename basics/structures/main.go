package main

import (
	"fmt"
	"strconv"
)

type Student struct {
	Id                                     int
	Name, Family, Fathername, NationalCode string
	ProvinceID, CityId                     int
	SalaryInfo                             StudentEconomicInfo
}
type StudentEconomicInfo struct {
	Salary  float32
	taxRate float32
}

func printSudentInf(s Student, showEconomicInfo bool) {
	var msg string = "id: " + strconv.Itoa(s.Id) + "\n" +
		"name: " + s.Name + "\n" +
		"family: " + s.Family + "\n" +
		"father name: " + s.Fathername + "\n" +
		"national code : " + s.NationalCode + "\n" +
		"province code : " + strconv.Itoa(s.ProvinceID) + "\n" +
		"city code : " + strconv.Itoa(s.CityId)
	if showEconomicInfo {
		msg += "salary :" + strconv.Itoa(int(s.SalaryInfo.Salary)) + "\n"
	}
	if showEconomicInfo {
		msg += "tax rate :" + strconv.Itoa(int(s.SalaryInfo.taxRate)) + "\n"
	}
	fmt.Println(msg)

}

type Rectangle struct {
	Length int
	Width  int
}

func calculatePerimeter(rectangle Rectangle) int {
	return rectangle.Width * 2
}
func calculateArea(rectangle Rectangle) int {
	return rectangle.Length * rectangle.Width
}
func printRetangleInfo(rectangle Rectangle) {
	fmt.Println("rectangle area : ", calculateArea(rectangle))
	fmt.Println("rectangle perimeter : ", calculatePerimeter(rectangle))
}
func main() {
	s := Student{}
	s.Id = 100
	s.Name, s.Family, s.Family, s.NationalCode = "a", "b", "c", "007"
	s.ProvinceID = 500
	s.CityId = 10
	s.SalaryInfo.Salary = 5500.299
	s.SalaryInfo.taxRate = 38.5
	printSudentInf(s, true)
	fmt.Println(s)
	mohsenRate := StudentEconomicInfo{6500, 40}
	mohsenInfo := Student{2, "mohsen", "zarrin", "moh...", "380", 1, 1, mohsenRate}
	fmt.Println(mohsenInfo)

	fmt.Println("...........................")
	rect := Rectangle{Width: 2, Length: 3}
	printRetangleInfo(rect)
	rect.Width = 4
	rect.Length = 4
	printRetangleInfo(rect)
}
