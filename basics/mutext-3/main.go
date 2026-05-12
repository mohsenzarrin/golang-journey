package main

import (
	"fmt"
	"sync"
)

type Income struct {
	source  string
	balance float32
}

func main() {

	incomes := []Income{
		{source: "Part Time ", balance: 1350},
		{source: "Full Time ", balance: 2350},
		{source: "WebSite  ", balance: 350},
		{source: "BitCoin  ", balance: 400},
	}

	var (
		allIncome float32
		wg        sync.WaitGroup
		mux       sync.Mutex
	)
	wg.Add(len(incomes))
	for i, inc := range incomes {
		go func(i int, inc Income, m *sync.Mutex) {
			defer wg.Done()
			for week := 1; week <= 52; week++ {
				m.Lock()
				allIncome += inc.balance
				m.Unlock()
			}
		}(i, inc, &mux)
	}
	wg.Wait()

	fmt.Printf("sum of your balance $%.2f", allIncome)

}
