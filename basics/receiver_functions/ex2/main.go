package main

import "fmt"

type ParkingRadif struct {
	parkingLevel  int
	parkingNo     int
	parkingIsUsed bool
}
type ParkingList struct {
	parkingsInfo []ParkingRadif
}

func reservParking(parkingList *ParkingList, parkingNo int) {
	parkingList.parkingsInfo[parkingNo].parkingIsUsed = true
}
func (parkingList *ParkingList) reservParking2(parkingNo int) {
	parkingList.parkingsInfo[parkingNo].parkingIsUsed = true
}
func (parkingList *ParkingList) leftParking(parkingNo int) {
	parkingList.parkingsInfo[parkingNo].parkingIsUsed = false
}
func main() {
	parkingList := ParkingList{make([]ParkingRadif, 4)}
	fmt.Println("..............initial..............")
	fmt.Println(parkingList)
	fmt.Println(".............................")

	/*	p1 := ParkingRadif{parkingLevel: 0, parkingIsUsed: false, parkingNo: 0}
		p2 := ParkingRadif{parkingLevel: 0, parkingIsUsed: false, parkingNo: 1}
		p3 := ParkingRadif{parkingLevel: 0, parkingIsUsed: false, parkingNo: 2}
		p4 := ParkingRadif{parkingLevel: 0, parkingIsUsed: false, parkingNo: 3}
		parkingList.parkingsInfo[0] = p1
		parkingList.parkingsInfo[1] = p2
		parkingList.parkingsInfo[2] = p3
		parkingList.parkingsInfo[3] = p4
		fmt.Println(parkingList)*/
	fmt.Println("..............reserv..............")
	reservParking(&parkingList, 2)
	fmt.Println(parkingList)
	fmt.Println(".............reserv...............")
	parkingList.reservParking2(3)
	fmt.Println(parkingList)
	fmt.Println("..............left..............")
	parkingList.leftParking(3)
	fmt.Println(parkingList)
	fmt.Println(".............reserv again...............")
	parkingList.reservParking2(3)
	fmt.Println(parkingList)
}
