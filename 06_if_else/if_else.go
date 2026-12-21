package main

import "fmt"

func main() {
	// age := 16

	/*
		if age >= 18 {
			fmt.Println("Person is an adult")
		} else {
			fmt.Println("Person is not an adult")
		}
	*/

	/*
		if age >= 18 {
			fmt.Println("Person is an adult")
		} else if age >= 12 {
			fmt.Println("Person is a teenager")
		} else {
			fmt.Println("Person is a kid")
		}
	*/

	var role = "admin"

	// var hasPermission = true
	var hasPermission = false

	if role == "admin" || hasPermission {
		fmt.Println("Enter")
	}

	// if role == "admin" && hasPermission {
	// 	fmt.Println("Enter")
	// }

	/*
		== -> this is a comparision operater
		&& -> this is a logical operator, all the condition have to be true
		|| -> this is a logical operator, one of all the condition have to be true
	*/

	/*
		if age := 15; age >= 18 {
			fmt.Println("you are an adult", age)
		}else if age >= 12 {
			fmt.Println("you are a teenager", age)
		}
	*/

	// go do not have ternary operator, u will have to use if-else
}
