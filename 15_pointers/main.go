package main

import "fmt"

// A pointer is a variable that stores the memory address of another variable.
// Operator	Meaning
// &	Gets the memory address of a variable
// *	Accesses the value stored at that address (dereferencing)
func changeNum(num *int) {
	*num = 5 
	fmt.Println("im changeNUm",*num)
}
func main() {
	num:=1
changeNum(&num)
fmt.Println("after chnage num",num)
fmt.Println("memmory address",&num)

}