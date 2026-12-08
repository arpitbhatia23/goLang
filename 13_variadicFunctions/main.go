package main

import "fmt"

// variacdic function
// a function which can take n numner of parameters
// for any type we use interface
func sum(nums ...int)int{
	total:=0
	for _,num :=range nums{
		total+=num
	}
	return  total
}
func main() {


fmt.Println(sum(1,2,3,4,5,6))

nums:=[]int{1,2,3,4,5,67,6}
// nums... it work as spread operator like js
fmt.Println(sum(nums...))


}