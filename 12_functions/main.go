package main

import "fmt"

// When parameters have the same type,
// we can write them as (a, b int).
func add(a, b int) int {
	return a + b
}

// A function can return multiple values.
// The return types must match the returned values.
func getLang() (string, int, bool) {
	return "golang", 1, false
}

// Higher-order function:
// A function that accepts another function as a parameter.
func processInt(fn func(int) int) {
	result := fn(1)
	fmt.Println("Processed:", result)
}

// Higher-order function:
// A function that accepts an int and returns another function.
func multiplier(x int) func(int) int {
	return func(y int) int {
		return x * y
	}
}

func main() {
	// Normal function
	result := add(1, 3)
	fmt.Println("Addition:", result)

	// Function returning multiple values
	fmt.Println( getLang())

	lang, version, isCompiled := getLang()
	fmt.Println(lang, version, isCompiled)

	// Anonymous function
	fn := func(a int) int {
		return a * 6
	}

	// Passing a function as an argument
	processInt(fn)

	// Passing an anonymous function directly
	processInt(func(a int) int {
		return a + 10
	})

	// Function returning another function
	double := multiplier(2)
	fmt.Println("Double:", double(5))

	triple := multiplier(3)
	fmt.Println("Triple:", triple(5))
}
