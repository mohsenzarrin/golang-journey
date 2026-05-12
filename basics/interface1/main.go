package main

import (
	"fmt"
)

type Preparer interface {
	prepareDish()
}

type Salad string
type Chicken string

func (s Salad) prepareDish() {
	fmt.Println("Prepare Salad Dish")
}
func (c Chicken) prepareDish() {
	fmt.Println("prepare chicken ")
}
func prepareDishes(dishes []Preparer) {
	for _, dish := range dishes {
		fmt.Println("the dish ")
		dish.prepareDish()
	}
}

func main() {
	dishes := []Preparer{Salad("Lemon Salad"), Chicken("JOJE Kebab")}
	prepareDishes(dishes)
}
