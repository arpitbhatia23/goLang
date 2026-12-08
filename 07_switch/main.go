package main

import (
	"time"
)

func main() {
	i := 5
	switch i {
	case 1:
		println("one")
	case 2:
		println("two")
	default:
		println("other")
	}

	// multipe condition switch

	switch time.Now().Weekday(){
	case time.Saturday ,time.Sunday:
		 println("weekend")
    default:
		println("workdays")
	}

	whoAmI:=func( i interface{})  {
		switch i.(type){
	    case int :
		println("integer")
		case string :
			println("string")
		default:
			println("other",)
	}
	}

	whoAmI(true)
}