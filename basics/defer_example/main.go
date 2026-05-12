package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

const LOG_FILE_NAME = "./log_folder/myfile.txt"

func main() {
	if file, err := os.Open(LOG_FILE_NAME); err == nil {
		defer file.Close()
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			fmt.Print(scanner.Text())
		}
		if err := scanner.Err(); err != nil {
			log.Fatal("error => ", err)
		}
	} else {
		log.Fatal("error => ", err)
	}

}
