package main

import "fmt"

type paymenter interface {
	pay(amount float32)
	refund(amount float32, account string)
}

/*
	- dont have to mention implements for interfaces
*/

/* 	solid principle - open close principle
classes and methods should be open fr extension but close for modification
*/

type payment struct {
	gateway paymenter
}

func (p payment) makePayment(amount float32) {
	// razorPaymentGw := razorpay{}
	// razorPaymentGw.pay(amount)

	// stripePaymentGw := stripe{}
	p.gateway.pay(amount)
}

type razorpay struct {
}

func (r razorpay) pay(amount float32) {
	//logic to payment
	fmt.Println("making payment using razorpay", amount)
}

type stripe struct{}

func (s stripe) pay(amount float32) {
	fmt.Println("making payment using stripe", amount)
}

type fakepayment struct{}

func (f fakepayment) pay(amount float32) {
	fmt.Println("making payment using fake gateway", amount)
}

type paypal struct{}

func (p paypal) pay(amount float32) {
	fmt.Println("making payment using paypal", amount)
}

func (p paypal) refund(amount float32, account string) {
	fmt.Println("refund payment", amount, "to account", account)
}

func main() {

	// stripePaymentGw := stripe{}
	// razorPayPaymentGw := razorpay{}
	// fakeGw := fakepayment{}
	paypalGw := paypal{}
	newPayment := payment{
		gateway: paypalGw,
	}

	newPayment.makePayment(100)
	newPayment.gateway.refund(100, "tushar")
}
