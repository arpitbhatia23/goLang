package main

func main() {
	// if else
	age := 12

	if age >= 18 {
		println("adult")
	} else {
		println("not an adult")
	}

	if age >= 18 {
		println("adult")
	} else if age >= 12 {
		println("teenager")
	} else {
		println("kid")
	}
	var role = "admin"
	var hasPermissions = false
	if role == "admin" && hasPermissions {
		println(("yes"))
	}
	// go does not have ternary operator
}