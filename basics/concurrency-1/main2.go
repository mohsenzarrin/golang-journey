package main

import (
	"fmt"
	"time"
)

func main() {
	testChannel2()
}
func worker(ch chan int) {
	for i := 0; i < 300; i++ {
		<-ch
		fmt.Println("processing ", i)
	}
}
func testChannel2() {
	testCh := make(chan int)
	defer close(testCh)
	go worker(testCh)
	for i := 0; i < 3; i++ {
		fmt.Println("sending ", i)
		testCh <- i
	}
}
func testChannel1() {
	coffeeCh := make(chan string)
	teaCh := make(chan string)
	lunchCh := make(chan string)
	dinnerCh := make(chan string)
	tickCh := time.Tick(500 * time.Millisecond)
	afterCh := time.After(5 * time.Second)
	go func() {
		time.Sleep(time.Second)
		coffeeCh <- "my coffee"
	}()
	go func() {
		time.Sleep(time.Second)
		teaCh <- "black tea"
	}()
	go func() {
		time.Sleep(time.Second)
		lunchCh <- "pizza"
	}()
	go func() {
		time.Sleep(time.Second)
		dinnerCh <- "soap"
	}()

	for { //
		select {
		case coffee := <-coffeeCh:
			fmt.Println("read from coffee channel ", coffee)
		case tea := <-teaCh:
			fmt.Println("read from tea channel ", tea)
		case lunch := <-lunchCh:
			fmt.Println("read from lunch channel ", lunch)
		case dinner := <-dinnerCh:
			fmt.Println("read from dinner channel ", dinner)
		case <-afterCh:
			return
		case tick := <-tickCh:
			fmt.Println("read from tick channel ", tick)
		default:

		}
	}
}
