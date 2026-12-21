package main

import "fmt"

func main() {
	// iterating over data structure : range

	nums := []int{6, 7, 8}

	//classic way
	/*
		for i := 0; i < len(nums); i++ {
			fmt.Println(nums[i])
		}
	*/

	sum := 0
	for i, num := range nums {
		fmt.Println(i, num)
		sum = sum + num
	}
	// fmt.Println(sum)

	for i, c := range "golang" {
		// fmt.Println(i, c)
		fmt.Println(i, string(c))
	}
}
