package main

import "fmt"

// by value
func changeNum(num int) {
	num = 5
	fmt.Println("In changeNum", num)
}

// by reference
func changeNumbByRef(num *int) {
	*num = 5
	fmt.Println("In changeNum", *num)
}

func main() {

	num := 1

	// changeNum(num)
	// fmt.Println("After changeNum", num)

	// fmt.Println("Memory address", &num)

	changeNumbByRef(&num)
	fmt.Println("After changeNum", num)

}
