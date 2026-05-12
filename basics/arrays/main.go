package main

import (
	"fmt"
)

var (
	partyArray []PartyInfo
	//partyArray2 [...]PartyInfo
	partyArray3 = make([]PartyInfo, 2, 2)
)

type PartyInfo = struct {
	PartyId   int
	PartyName string
	isEnable  bool
}

func checkEnabledParty(party PartyInfo) {
	if party.isEnable {
		fmt.Println("party ", party.PartyName, " is enabled")
	}
	fmt.Println("party ", party.PartyName, " is disabled")
}
func changePartyStatus(partyId int) []PartyInfo {
	arr := []PartyInfo{}
	for _, p := range partyArray {
		if p.PartyId == partyId {
			if !p.isEnable {
				p.isEnable = true
				fmt.Println(" party ", p.PartyName, " changed status!")

			} else {
				fmt.Println(" party ", p.PartyName, " is already enabled!")
			}
			break
		}
		arr = append(arr, p)
	}
	return arr
}
func printAllParty(party []PartyInfo) {
	for _, p := range party {
		fmt.Println(p)
	}
}
func addParty(party PartyInfo) {
	partyArray = append(partyArray, party)
}
func main() {
	p1 := PartyInfo{1, "a", false}
	p2 := PartyInfo{2, "b", false}
	partyArray = append(partyArray, p1)
	partyArray = append(partyArray, p2)
	printAllParty(partyArray)
	p3 := PartyInfo{3, "c", false}
	addParty(p3)
	//printAllParty(partyArray)
	fmt.Println("......")
	party := partyArray[0]
	partyArray = changePartyStatus(party.PartyId)
	printAllParty(partyArray)

}
