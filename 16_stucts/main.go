package main

import (
	"fmt"
	"time"
)

// Order represents an order placed by a customer.
type Order struct {
	id        string
	amount    float32
	status    string
	createdAt time.Time

	// Customer is embedded in Order.
	// This is called struct embedding in Go.
	Customer
}

// Customer stores basic customer information.
type Customer struct {
	name  string
	phone int
}

// newOrder creates a new Order and returns its pointer.
//
// Returning a pointer allows us to modify the original
// order without copying the entire struct.
func newOrder(id string, amount float32, status string) *Order {
	myOrder := Order{
		id:     id,
		amount: amount,
		status: status,
	}

	return &myOrder
}

// ChangeStatus is a method with a pointer receiver.
//
// A pointer receiver allows the method to modify
// the original Order's status.
func (o *Order) ChangeStatus(status string) {
	o.status = status
}

// GetAmount returns the order's amount.
//
// A value receiver is sufficient because this method
// only reads the Order and does not modify it.
func (o Order) GetAmount() float32 {
	return o.amount
}

func main() {
	// Go automatically assigns zero values to fields
	// that are not initialized.
	//
	// string  -> ""
	// int     -> 0
	// float32 -> 0
	// bool    -> false
	// time.Time -> zero time

	order := newOrder("1", 230.88, "paid")

	// Set the order creation time to the current time.
	order.createdAt = time.Now()

	fmt.Println("Created at:", order.createdAt)

	// Update the order status using a pointer receiver.
	order.ChangeStatus("unpaid")

	fmt.Println("Order:", order)

	// Get the order amount using a value receiver.
	fmt.Println("Amount:", order.GetAmount())

	// Anonymous struct:
	// A struct can be declared without creating
	// a separately named type.
	language := struct {
		name   string
		isGood bool
	}{
		"golang",
		true,
	}

	fmt.Println("Language:", language)

	// Create a Customer value.
	newCustomer := Customer{
		name:  "Aurpit",
		phone: 12345678,
	}

	// Create another order.
	myOrder := newOrder("2", 430.30, "paid")

	// Assign the customer to the embedded Customer field.
	myOrder.Customer = newCustomer

	fmt.Println("Customer order:", myOrder)
}
