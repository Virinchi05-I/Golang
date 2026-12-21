package main

import "fmt"

func add(a, b int) int {
	return a + b
}

func getLanguages() (string, string, int) {
	return "Java", "Golang", 12
}

func processIt(fn func(a int) int) {
	fn(1)
}
func main() {
	result := add(5, 3)
	fmt.Println(result)

	lang1, lang2, age := getLanguages()
	fmt.Println(lang1, lang2, age)

	fn := func(a int) int {
		return 2
	}
	processIt(fn)

}
