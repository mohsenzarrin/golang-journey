package main

import (
	"fmt"
	"strings"
	"time"
)

const JSON_EXAMPLE = `{"id":1 , "name":"mohsen" , "family":"zarrin" , "status":true}`

type Title string
type Name string

type LendAudit = struct {
	checkin  time.Time
	checkout time.Time
}

type BookEntry = struct {
	totalBook int
	totalLend int
}
type Members = struct {
	MemberName Name
	books      map[Title]LendAudit
}
type Liberary = struct {
	members map[Name]Members
	books   map[Title]BookEntry
}

func modifyJsonBody(jsonBody *string, oldNodeName string, newNodeName string) {
	s := strings.Replace(*jsonBody, oldNodeName, newNodeName, 1)
	*jsonBody = s
	fmt.Println("s:", s)
}
func replaceString(oldString *string, newString string) {
	*oldString = newString
}
func firstMethod() {
	var first int = 100
	second := &first /// create pointer & second variable refer to first
	fmt.Println("first", first, "second", *second)
	*second += 1 /// change refer value by pointer
	fmt.Println("first", first, "second", *second)
	first += 1
	fmt.Println("first", first, "second", *second)
	fmt.Println("..........................................")
	jsonbody := JSON_EXAMPLE
	fmt.Println("json body", jsonbody)
	modifyJsonBody(&jsonbody, "family", "familyname")
	fmt.Println("json body", jsonbody)
	fmt.Println("..........................................")
	firstFamilyName := "ahmadi"
	secondFamilyName := "zarrin"
	fmt.Println("firstFamilyName", firstFamilyName, "secondFamilyName", secondFamilyName)
	replaceString(&firstFamilyName, secondFamilyName)
	fmt.Println("firstFamilyName", firstFamilyName, "secondFamilyName", secondFamilyName)
}

type PartyInfo = struct {
	PartyId     int
	PartyName   string
	PartyStatus bool
}

func changePartyStatus(partyInfo *PartyInfo, newStatus bool) {
	partyInfo.PartyStatus = newStatus /// here is the . works as a *
}

func secondMethod() {
	p := PartyInfo{1, "Apple Company", true}
	p1 := PartyInfo{2, "Amazon Company", true}
	fmt.Println(p, p1)
	changePartyStatus(&p, false)
	changePartyStatus(&p1, false)
	fmt.Println(p, p1)

}
func main() {
	secondMethod()
}
