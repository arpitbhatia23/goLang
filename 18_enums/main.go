package main

import "fmt"

// enumerated types go didn't have inbuilt enum

type OrderStatus string 

const ( Received OrderStatus ="recived"
	    Confirmed OrderStatus ="confirmed"
		Prepared  OrderStatus ="perpared"
		Delivered OrderStatus ="delivered"   ) 


func changeOderStatus(status OrderStatus) {
	fmt.Println("changing order status to",status)
}
func main() {

	changeOderStatus(Prepared)

}