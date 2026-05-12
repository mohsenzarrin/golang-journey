package main

import (
	"fmt"
	"time"
)

func worker(workerId int, jobs <-chan Job) {
	for c := range jobs {
		fmt.Printf("worker %d is processing job #%d \n", workerId, c.ID)
		time.Sleep(300 * time.Millisecond)
	}
}

type Job struct {
	ID int
}

func main() {
	myChan := make(chan Job, 3)
	defer close(myChan)
	for i := 0; i < 3; i++ {
		go worker(i, myChan)
	}
	fmt.Println(".....")
	id := 0
	for {
		myChan <- Job{ID: id}
		id++
	}
}
