package main

import "fmt"

/*
	for loops -> go only has for loops and not while loops,
	but we can create while loops from for loops
*/

func main() {

	/*
		// while loops we can make while using for loop
			i := 1
			for i <= 3 {
				fmt.Println(i)
				i = i + 1
			}
	*/

	// infinite loop

	/*
		for{
			println("1")
		}
	*/

	//classic for loop
	/*
		for i := 0; i <= 3; i++ {

			// if i == 1 {
			// 	continue
			// }

			// if i == 3 {
			// 	break
			// }

			fmt.Println(i)
		}
	*/

	/*
		break -> 	this keyword is used when u want to stop the loop or
				 	want to break the loop at a particular step that depends
					on the condition provided

		continue -> continue is used when u want to perform an action at
					a particular step of the loop
	*/

	// another way to use a for loop (different syntax)
	for i := range 11 {
		fmt.Println(i)
	}

	/* This range is a keyword used in for loop for give a range for the iterator*/
}
