package main

import "fmt"

func main() {
    // Numbered sequence of a specific length
    var nums [5]int

    nums[0] = 0

    fmt.Println(nums)

	var num=[4]int{1,2,3,4}
	fmt.Print(num)

	// short hand 
	arr:=[4]string{"a","b","c","d"}
	fmt.Print(arr)

	var boolean [5]bool
	boolean[4]=true
fmt.Print(boolean)

//  2d array

arrnums:=[2][2]int{{1,2},{2,4}}
fmt.Println(arrnums)


// array are fixed size that is perdictable
// constant time access
// memory optimazation
}