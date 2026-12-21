package main

import "fmt"

func main() {
	/*
		once a variable is intialized then u have to use that variable
		otherwise delete it the complier will complian.
		var is the keyword, n -> name of variable,
		after that u can assign the datatype.
	*/
	var n string = "gloang"
	// var n = "gloang"  	/* this would be correct also, because then the variable will take the datatype of the value */
	// var isAdult = true or var isAdult bool = false
	// var age = 18  or var age int = 18

	// shorthand syntax
	name := "Golang"

	fmt.Println(n)
	fmt.Println(name)

	var t string // we can intialize the var also with assigning any value to it
	t = "tushar"
	fmt.Println(t)

	var price float32 = 35.2 //how to create float variable
	fmt.Println(price)

}
