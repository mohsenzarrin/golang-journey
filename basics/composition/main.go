package main

import "fmt"

type user struct {
	id                 int
	name               string
	family             string
	username           string
	userAccessInfoList []userAccessInfo
}
type userAccessInfo struct {
	unitName  string
	ipAddress string
}

func (u user) printUserInfo() {
	fmt.Printf("userId: %v , userName: %v , access count %v", u.id, u.username, len(u.userAccessInfoList))
	for _, a := range u.userAccessInfoList {
		fmt.Printf("accessIp %v", a.ipAddress)
	}
}
func main() {
	userAccess := make([]userAccessInfo, 0)
	userAccess = append(userAccess, userAccessInfo{"IT department", "192.168.165.5"})
	newUser := user{1, "mohsen", "zarrin", "mohsen.zarrin", userAccess}
	newUser.printUserInfo()

}
