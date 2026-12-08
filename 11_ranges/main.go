package main

import (
	"fmt"
)

// iterating over data structures
func main() {
 nums:=[]int{6,7,8}
// classic loop
 for i:=0; i<len(nums);i++{
	fmt.Println((nums[i]))
 }
//  with range

for i,num:=range nums{
  fmt.Println(i,num)
}

// sum

sum:=0
for _,num:=range nums{
	sum +=num
}
fmt.Println(sum)
// iterate map
m:=map[string]string{"name":"john","surname":"doe"}

for k,v:=range m {
	fmt.Println(k,v)
}

// unicode code
// starting byte of rune
for i,c :=range "golang"{
	fmt.Println(i,string(c))
}

}