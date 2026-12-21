package main

import "fmt"

func printSlice[T comparable](items []T) {
	for _, item := range items {
		fmt.Println(item)
	}
}
func printTwoSlice[T comparable, V string](items []T, names V) {
	for _, item := range items {
		fmt.Println(item, names)
	}
}

// comparable ->

// type stack[T any] struct {
// 	elements []T
// }

func main() {
	// nums := []int{1, 2, 3}
	// names := []string{"golang", "javascript"}
	val := []bool{true, false, true}
	printSlice(val)
	printTwoSlice(val, "Tushar")

	// myStack := stack[string]{
	// 	elements: []string{"golang", "javascript"},
	// }
	// fmt.Println(myStack)
}
