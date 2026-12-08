package main

import "fmt"

type payment struct {
	gateway paymenter
}

type paymenter interface{
	pay(amount float32)
}

func (p payment) makePayment(amount float32) {
	p.gateway.pay(amount)
}

type razorpay struct{}
type stripe struct{}
type fakeGateway struct{}
type paypal struct{}
func(p paypal)pay(amount float32){
    fmt.Println("making payment using paypal gateway",amount)

}

func (f fakeGateway)pay(amount float32){
	fmt.Println("making payment using fake gateway",amount)

}

func (r razorpay) pay(amount float32) {
	fmt.Println("making payment using razorpay",amount)
}
func (s stripe) pay(amount float32) {
	fmt.Println("making payment using stripe",amount)
}

func main() {
	newPayment:=payment{gateway: paypal{}}
	
	newPayment.makePayment(203.85)
}