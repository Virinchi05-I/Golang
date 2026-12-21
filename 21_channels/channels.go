package main

import (
	"fmt"
	"time"
)

func processNum(numChan chan int) {
	for num := range numChan {
		fmt.Println("Process number", num)
		time.Sleep(time.Second * 1)
	}
}

func sum(result chan int, num1 int, num2 int) {
	sum := num1 + num2
	result <- sum
}
func main() {

	// messageChan := make(chan string)
	// messageChan <- "ping"
	// msg := <-messageChan
	// fmt.Println(msg)

	// numChan := make(chan int)
	// go processNum(numChan)
	// for {
	// 	numChan <- rand.Intn(100)
	// }

	result := make(chan int)
	go sum(result, 4, 5)
	res := <-result
	fmt.Println(res)

	// time.Sleep(time.Second * 2)
}
