package main

// for only construct in go for looping
func main() {

	//while loop with for
	i:=1
	for i<=3{
		println(i)
		i++
	}

	// infinte loop

	// for{
	// 	println(1)
	// }

	// classic for loop

	for i:=0 ;i<=3 ;i++{
		println(i)
	}
	// in go version 1.22 it intoudce range

	for i:=range(4){
		print(i)
	}


	
}