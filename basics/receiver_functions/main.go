package main

import "fmt"

type MyCoordinate struct {
	coordinatX int
	coordinatY int
}

func shiftCoordinate(x, y int, coordinate *MyCoordinate) {
	coordinate.coordinatX += x
	coordinate.coordinatY += y
}
func (coordinate MyCoordinate) shiftCoordinateByReceiverFunction2(x, y int) { // pointer receiver function
	coordinate.coordinatX += x
	coordinate.coordinatY += y
}

func (coordinate *MyCoordinate) shiftCoordinateByReceiverFunction(x, y int) { // pointer receiver function
	coordinate.coordinatX += x
	coordinate.coordinatY += y
}
func simpleFunc3() {
	coordinate := MyCoordinate{8, 5}
	coordinate.shiftCoordinateByReceiverFunction2(1, 1)
	fmt.Println("coordinate x:", coordinate.coordinatX, "coordinate y:", coordinate.coordinatY)

}
func simpleFunc2() {
	coordinate := MyCoordinate{8, 5}
	coordinate.shiftCoordinateByReceiverFunction(1, 1)
	fmt.Println("coordinate x:", coordinate.coordinatX, "coordinate y:", coordinate.coordinatY)

}
func simpleFunc() {
	coordinate := MyCoordinate{8, 5}
	shiftCoordinate(1, 1, &coordinate)
	fmt.Println("coordinate x:", coordinate.coordinatX, "coordinate y:", coordinate.coordinatY)
}
func main() {
	simpleFunc()
	simpleFunc2()
	simpleFunc3()
}
