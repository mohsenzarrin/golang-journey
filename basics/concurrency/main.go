package main

import (
	"fmt"
	"sync"
	"time"
)

func func2() {
	//myChannel := make(chan string, 2)
	var a, b, c = 1, 2, 3
	var wg sync.WaitGroup
	wg.Add(3)
	go func() {
		fmt.Println(a)
		wg.Done()
	}()
	go func() {
		fmt.Println(b)
		wg.Done()
	}()
	go func() {
		wg.Done()
		fmt.Println(c)
	}()
	wg.Wait()
	fmt.Println("finished....")
}
func main() {
	//func1()
	channel3()
}

func sayHello(ch chan string) {
	time.Sleep(5 * time.Second)
	ch <- "hello channel" // blocking
}
func channel1() {
	ch := make(chan string, 1)
	go sayHello(ch) // non blocking
	//go sayHello(ch) // non blocking
	fmt.Println("waiting ...")
	msg := <-ch // blocking
	fmt.Println(msg)
	msg = <-ch // blocking
	fmt.Println(msg)
}
func readCh(ch chan int) {
	time.Sleep(5 * time.Millisecond)
	t := <-ch
	fmt.Println("Task ", t, "done")
}
func channel2() {
	ch := make(chan int, 3)
	//var vv int
	for i := 0; i < 100; i++ {
		ch <- i
		go readCh(ch)
		//vv = <-ch
		//fmt.Println("done...", vv)
	}
}

func channel3() {
	ch := make(chan string, 3)
	ch <- "one"
	ch <- "two"
	close(ch)
	for c := range ch {
		fmt.Println(c)
	}
}
func func1() {
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		for i := 'A'; i <= 'Z'; i++ {
			fmt.Print(string(i))
			time.Sleep(time.Millisecond * 50)
		}
		wg.Done()
	}()
	go func() {
		for i := 1; i <= 26; i++ {
			fmt.Print(i)
			time.Sleep(time.Millisecond * 50)
		}
		wg.Done()
	}()
	wg.Wait()
	fmt.Println("\n")
	fmt.Println("finsihed")

}
