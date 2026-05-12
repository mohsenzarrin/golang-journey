package main

import (
	"fmt"
)

var (
	ordersItem = make(map[int]Orders)
)

type Orders = struct {
	OrderId    int
	OrderName  string
	OrderCost  int
	OrderCount int
}

func main() {
	//firstMapExample()
	//secondMapExample()
	fourthMapsExample()
}
func foundOrder(orderId int) bool {
	_, found := ordersItem[orderId]
	return found
}
func printBill() {
	var totalCount, sumbill int
	fmt.Println("your bill ")
	for i, o := range ordersItem {
		sumbill += o.OrderCost * o.OrderCount
		fmt.Println("item ", i, "\t", o.OrderName, "\t", o.OrderCount, "\t", o.OrderCost, "\t", o.OrderCost*totalCount)
	}
	fmt.Println("..................................... ")
	fmt.Println("your order items: ", len(ordersItem), " , sum of bill :", sumbill, " $")

}
func addOrderList(order ...Orders) {
	for _, o := range order {
		if !foundOrder(o.OrderId) {
			ordersItem[o.OrderId] = o
			fmt.Println("order id :", o.OrderId, " added to map")
		} else {
			fmt.Println("order id :", o.OrderId, " already exists in map ")
		}
	}
}
func addOrders(order Orders) {
	if !foundOrder(order.OrderId) {
		ordersItem[order.OrderId] = order
		fmt.Println("order id :", order.OrderId, " added to map")
	} else {
		fmt.Println("order id :", order.OrderId, " already exists in map ")
	}
}
func printOrders() {
	for _, o := range ordersItem {
		fmt.Println(o)
	}
}
func deleteOrders(order Orders) {
	delete(ordersItem, order.OrderId)
}

type ServerStatusInfo = struct {
	serverIP     string
	serverStatus bool
}

const (
	Offline    = 0
	Online     = 1
	Maintenace = 2
	OutOfUse   = 3
	BadGateway = 4
)

func printServerInfo(info map[string]int) {
	var totalOffline, totalOnline, totalMaintenace, totalOutOfUse, totalBadGateway int
	for _, s := range info {
		switch s {
		case Offline:
			totalOffline += 1
		case Online:
			totalOnline += 1
		case Maintenace:
			totalMaintenace += 1
		case OutOfUse:
			totalOutOfUse += 1
		case BadGateway:
			totalBadGateway += 1
		default:
			fmt.Println("unkhnown status")
		}
	}
	fmt.Println("totalOffline:", totalOffline)
	fmt.Println("totalOnline:", totalOnline)
	fmt.Println("totalMaintenace:", totalMaintenace)
	fmt.Println("totalOutOfUse:", totalOutOfUse)
	fmt.Println("totalBadGateway:", totalBadGateway)
}
func fourthMapsExample() {
	fmt.Println("...................")
	servers := []string{"192.168.110.80", "192.168.110.10", "192.168.110.40", "192.168.110.50", "192.168.110.20"}
	serverInfo := make(map[string]int)
	for i, s := range servers {
		fmt.Println(i)
		serverInfo[s] = i
	}
	printServerInfo(serverInfo)
}
func thirdMapExample() {
	serverStatus := make(map[string]ServerStatusInfo)
	ssi1 := ServerStatusInfo{"192.168.160.80", true}
	ssi2 := ServerStatusInfo{"192.168.160.40", false}
	serverStatus[ssi1.serverIP] = ssi1
	serverStatus[ssi2.serverIP] = ssi2
	fmt.Println(ssi1, ssi2)
}
func secondMapExample() {
	o1 := Orders{1, "eggs", 25, 12}
	o2 := Orders{2, "icecream", 2, 2}
	o3 := Orders{3, "chocolate", 20, 8}
	addOrders(o1)
	addOrderList(o2, o3)
	printOrders()

	printBill()
}
func firstMapExample() {
	shoppingList := make(map[string]int) // name , count
	shoppingList["eggs"] = 12
	shoppingList["soap"] = 4
	shoppingList["spoggity"] = 14

	shoppingList["eggs"] += 1

	fmt.Println(shoppingList)
	v, found := shoppingList["eggs1"]
	if !found {
		fmt.Println("eggs1 not found")
	} else {
		fmt.Println("item :", v, " was found")
	}
}
