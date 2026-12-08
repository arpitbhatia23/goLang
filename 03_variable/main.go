package main

import "fmt"

func main() {
    // 1. Explicit variable declaration
    var name string = "Golang"
    fmt.Println(name)

    // 2. Type inference
    var language = "Java"
    fmt.Println(language)

    // 3. Short variable declaration
    age := 30
    fmt.Println(age)

    // 4. Multiple variables
    country, year := "India", 2026
    fmt.Println(country, year)

	var price=30.5
	println(price)
	// we can;t we decalre := vaiable outside function
}
