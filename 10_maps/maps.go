package main

import (
	"fmt"
	"maps"
)

func main() {
	// maps -> hash, object, dict

	m := make(map[string]string) // -> this is how to intialize map,
	//  the type inside bracket is for key and outside one is for value

	//setting an element
	m["name"] = "golang"
	m["area"] = "backend"

	//get an element
	// fmt.Println(m["name"], m["area"])

	// Note - if key does not exists in the map then it returns falsy value
	// for int it would be 0, for string it wuld be an empty string and for boolean it would be false

	// fmt.Println(m["phone"])

	p := make(map[string]int)
	p["age"] = 24
	p["price"] = 50

	/*
		fmt.Println(p)
		delete(p, "price")
		fmt.Println(p)

		clear(p)
		fmt.Println(p)
	*/
	/*
		delete func -> inbuilt function to delete a particular element from the map
		clear func -> inbuilt function to clear the whole map
	*/

	n := map[string]int{"price": 40, "phone": 3}
	// fmt.Println(n)

	v, ok := n["price"]
	fmt.Println(v, ok)

	/*
		if ok {
			fmt.Println("all ok")
		} else {
			fmt.Println("not ok")
		}
	*/

	m1 := map[string]int{"price": 40, "phone": 3}
	m2 := map[string]int{"price": 40, "phone": 3}
	fmt.Println(maps.Equal(m1, m2)) // -> this is to compare to maps
}
