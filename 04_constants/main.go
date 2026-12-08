package main

func main() {
	// constant in go
	// we can asgin const outside the function
	const name string = "golang"
	println(name)

	const (
		port = 5000
		host = "localHost"
	)
	println(port, host)
}