package main

import (
	"fmt"
)

func printSlice[T int|string|bool](item []T) {
	for _, i := range item {
		fmt.Println(i)
	}
}

type Stack[T comparable] struct{
	elements []T
}
func main() {
	// nums:=[]int{1,2,3,4}
	name:=[]string{"a","b","c"}
	printSlice(name)

	myStack:=Stack[string]{elements:[]string{"golang","f"}}
	fmt.Println(myStack)
}