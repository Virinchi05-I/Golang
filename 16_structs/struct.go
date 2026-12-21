package main

import (
	"fmt"
	"time"
)

// order struct
type customer struct {
	name  string
	phone string
}
type order struct {
	id        string
	amount    float32
	status    string
	createdAt time.Time // nanosecond precision
	customer            // struct embbedding into another struct
}

func newOrder(id string, amount float32, status string) *order {
	myOrder := order{
		id:     id,
		amount: amount,
		status: status,
	}
	return &myOrder
}

// receiver type
func (o *order) changeStatus(status string) {
	o.status = status
}

func (o order) getAmount() float32 {
	return o.amount
}

func main() {

	// myOrder := order{
	// 	id:     "1",
	// 	amount: 50.00,
	// 	status: "received",
	// }

	myOrder := newOrder("1", 50.00, "recived")

	myOrder.changeStatus("confirmed")
	myOrder.createdAt = time.Now()
	// fmt.Println("Order Struct", myOrder)
	// fmt.Println(myOrder.getAmount())

	// language := struct {
	// 	name   string
	// 	isGood bool
	// }{"golang", true}
	// fmt.Println(language)

	newCustomer := customer{
		name:  "John",
		phone: "8287829203",
	}

	newOrder := order{
		id:       "1",
		amount:   40,
		status:   "recived",
		customer: newCustomer,
	}

	fmt.Println(newOrder)

	/*
		composition -
	*/
}
