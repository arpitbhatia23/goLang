package main

import "fmt"

// maps are hash object etc
func main() {
	m := make(map[string]string)

	m["name"] = "golang"
	m["area"] = "backend"
	print(m["name"])
	// if key not exits in map then it return nothing in string in int it return 0 and boolean it reuturn false
	fmt.Println(m["a"])

	n:=make(map[string]int)
	n["age"]=80

	fmt.Println(n["age"])
	// it return zero here
	fmt.Println(n["phone"])

	// clear fucntion is use to clear map

	clear(m)
    fmt.Println(m)
	// short hand or another way to create map

	b:=map[string]string{"name":"aurpit","surname":"bhatia"}

	fmt.Println(b)

	K,ok:=b["name"]

	fmt.Println(K)
	if ok {

		fmt.Println("ok")
	}else{
		println("not found")
	}

//  maps.equal is use to check that two maps are equal or not

}