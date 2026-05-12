package main

import (
	"fmt"
	"sync"
	"time"
)

type incomeStruct struct {
	source  string
	balance float32
}

func main() {
	var (
		allYourBalance float32
		balanceMux     sync.Mutex
		wg             sync.WaitGroup
	)

	fmt.Println("calculation of your balance ")

	yourIncomeList := []incomeStruct{
		{source: "Pooyesh income ", balance: 1500},
		{source: "webs site income ", balance: 600},
		{source: "part time job", balance: 100},
	}

	wg.Add(len(yourIncomeList))
	for i, income := range yourIncomeList {
		go func(i int, inc float32) {
			//calc your salary -- yearly
			defer wg.Done()
			for week := 1; week <= 52; week++ {
				balanceMux.Lock()
				allYourBalance += income.balance
				balanceMux.Unlock()
				fmt.Printf("in %d th week your {%s job} , you got  $%.2f \n", week, income.source, income.balance)
			}
		}(i, income.balance)
		time.Sleep(time.Second * 5)
	}
	fmt.Println("wait for calc...")
	wg.Wait()
	fmt.Printf("all your balance is : $%.2f", allYourBalance)
}
