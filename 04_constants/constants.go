package main

import "fmt"

func main() {
	const name = "golang"
	// name = "javascript"

	/* any other value can't be assigned once declared
	at the time of intialization,
	I can also define outside scoopr of function */

	const (
		port = 5000
		host = "localhost"
	) // -> can be assigned ina group

	fmt.Println(port, host)

}
