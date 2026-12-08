package main

import "fmt"

// Closures are similar to JavaScript closures.
// A closure is a function that remembers and accesses
// variables from its parent scope, even after the
// parent function has finished executing.
func counter()func()int{
	 count  :=  0

	 return func()int{
		 count++

		 return count
	 }
}
func main() {

	increment:= counter()
  fmt.Println(increment())
  fmt.Println(increment())
  fmt.Println(increment())
  fmt.Println(increment())
}