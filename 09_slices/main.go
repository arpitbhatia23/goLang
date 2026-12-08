package main

import (
	"fmt"
	"slices"
)

func main() {
	// ==========================================
	// SLICES IN GO
	// ==========================================

	// A slice is a dynamically sized, flexible view
	// of an underlying array.
	//
	// Unlike arrays, slices can grow or shrink.
	// Slices are one of the most commonly used
	// data structures in Go.

	// ------------------------------------------
	// 1. DECLARING A SLICE
	// ------------------------------------------

	// Declares a nil slice.
	// Its default value is nil (similar to null in JS).
	// It has zero length and zero capacity.

	var nums []int

	fmt.Println(nums)        // []
	fmt.Println(len(nums))   // 0
	fmt.Println(cap(nums))   // 0
	fmt.Println(nums == nil) // true

	// ------------------------------------------
	// 2. INITIALIZING A SLICE USING make()
	// ------------------------------------------

	// Syntax:
	// make([]dataType, length, capacity)
	//
	// length   = number of existing elements
	// capacity = available space in the underlying array

	num := make([]int, 2, 6)

	fmt.Println(num)        // [0 0]
	fmt.Println(len(num))   // 2
	fmt.Println(cap(num))   // 6
	fmt.Println(num == nil) // false

	// Elements are initialized with the zero value
	// of their data type. For int, it is 0.

	// ------------------------------------------
	// 3. LENGTH vs CAPACITY
	// ------------------------------------------

	// len() returns the number of elements
	// currently present in the slice.
	//
	// cap() returns the maximum number of elements
	// the slice can hold before requiring a larger
	// underlying array.

	fmt.Println("Length:", len(num))
	fmt.Println("Capacity:", cap(num))

	// ------------------------------------------
	// 4. APPENDING ELEMENTS
	// ------------------------------------------

	// append() adds elements to the end of a slice.
	//
	// Syntax:
	// slice = append(slice, element)
	//
	// append() returns an updated slice.
	// Always assign the returned slice because
	// the underlying array may change.

	nums = append(nums, 1)
	nums = append(nums, 2)
	nums = append(nums, 3)
	nums = append(nums, 4)
	nums = append(nums, 5)
	nums = append(nums, 6)
	nums = append(nums, 7)

	fmt.Println("Elements:", nums)
	fmt.Println("Length:", len(nums))
	fmt.Println("Capacity:", cap(nums))

	// ------------------------------------------
	// 5. APPENDING MULTIPLE ELEMENTS
	// ------------------------------------------

	// We can append multiple elements at once.

	nums = append(nums, 8, 9, 10)

	fmt.Println(nums)

	// ------------------------------------------
	// 6. APPENDING ANOTHER SLICE
	// ------------------------------------------

	moreNums := []int{11, 12, 13}

	// The ... operator expands a slice into
	// individual arguments for append().

	nums = append(nums, moreNums...)

	fmt.Println(nums)

	// ------------------------------------------
	// 7. ITERATING OVER A SLICE
	// ------------------------------------------

	// range returns the index and value
	// of each element in the slice.

	for index, value := range nums {
		fmt.Println("Index:", index, "Value:", value)
	}

	// ------------------------------------------
	// 8. SLICE LITERAL (SHORT DECLARATION)
	// ------------------------------------------

	// We can directly initialize a slice
	// using a slice literal.

	arr := []int{}

	fmt.Println(arr)        // []
	fmt.Println(len(arr))   // 0
	fmt.Println(cap(arr))   // 0
	fmt.Println(arr == nil) // false

	// Another example:
	arr2 := []int{10, 20, 30, 40}

	fmt.Println(arr2)

	// ------------------------------------------
	// 9. ACCESSING AND MODIFYING ELEMENTS
	// ------------------------------------------

	// We can access elements using their index.
	// Indexing starts from 0.

	arrs := make([]int, 2)

	arrs[0] = 1
	arrs[1] = 2

	fmt.Println(arrs) // [1 2]

	// Modify an existing element.
	arrs[0] = 100

	fmt.Println(arrs) // [100 2]

	// IMPORTANT:
	// You cannot assign to an index that does not exist.
	// Use append() to add new elements.

	arr = append(arr, 4)

	fmt.Println(arr) // [4]

	// ------------------------------------------
	// 10. COPYING A SLICE USING copy()
	// ------------------------------------------

	// copy(destination, source)
	//
	// Copies elements from source into destination.
	//
	// IMPORTANT:
	// copy() copies up to the minimum of:
	// len(destination) and len(source).
	//
	// It does not automatically increase destination length.

	num1 := []int{10, 20, 30, 40}

	num2 := make([]int, len(num1))

	copied := copy(num2, num1)

	fmt.Println("Copied elements:", copied)
	fmt.Println("Source:", num1)
	fmt.Println("Destination:", num2)

	// Modifying the destination does not modify
	// the source because their elements are copied
	// into separate underlying arrays.

	num2[0] = 999

	fmt.Println("After modification:")
	fmt.Println("Source:", num1)
	fmt.Println("Destination:", num2)

	// ------------------------------------------
	// 11. SLICING A SLICE
	// ------------------------------------------

	numbers := []int{10, 20, 30, 40, 50}

	// Syntax:
	// slice[start:end]
	//
	// start is inclusive.
	// end is exclusive.

	sub := numbers[1:4]

	fmt.Println(sub) // [20 30 40]

	// ------------------------------------------
	// 12. DELETING AN ELEMENT
	// ------------------------------------------

	// Go does not have a built-in delete method
	// for removing an element by index.
	//
	// We can use append() to combine the elements
	// before and after the index.

	values := []int{10, 20, 30, 40, 50}

	index := 2

	values = append(values[:index], values[index+1:]...)

	fmt.Println(values) // [10 20 40 50]

	// ------------------------------------------
	// 13. CLEARING A SLICE
	// ------------------------------------------

	// clear() sets all elements to their zero value.
	// It does not change the length or capacity.

	clear(values)

	fmt.Println(values) // [0 0 0 0]

	// slice operator
	
	var slcienum=[]int{1,2,3,4,5}
	fmt.Println(slcienum[1:3])//[2 3]
	fmt.Println(slcienum[:3])//[1 2 3]
	fmt.Println(slcienum[3:]) // [4 5]


	// slice package

	var nums3=[]int{1,2}
	nums4:=[]int{1,2}

	fmt.Println((slices.Equal(nums3,nums4)))
// two d slices
	var twoDslice=[][]int{{1,2,3},{4,5,6}}

fmt.Println(twoDslice)
}
