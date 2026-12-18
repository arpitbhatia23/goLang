package main

import (
	"fmt"
	"time"
)

// sending

// func processsNum(numChan chan int) {
// 	for num := range numChan{

// 		fmt.Println("procesing number",num)

// 		time.Sleep(time.Second)
// 	}
// }

// receving
func sum(result chan int ,num1 int ,num2 int){
	numResult :=num1+num2
	result<-numResult
}

// go routine syncnizer
func task(done chan bool){
	defer func ()  {done<-true}()
	fmt.Println("processing...")
}
func emailSender(emailChan <-chan string, done chan<- bool){
	defer func ()  {
	done<-true	
	}()
	for email:=range emailChan{
		fmt.Println("sending email to ",email)
		time.Sleep(time.Second)
	}
}
func main() {

	// messageChan := make(chan string)

	// messageChan <- "ping" // blocking

	// mes := <-messageChan

	// fmt.Print(mes)
	// fatal error: all goroutines are asleep - deadlock!

	// goroutine 1 [chan send]:
	// main.main()
	//         E:/go/21_channels/main.go:9 +0x36
	// exit status 2
	// numCham := make(chan int)
	// go processsNum(numCham)

	// for {
	// 	numCham<-rand.Intn(100)
	// }
    chan1:=make(chan int)
    chan2:=make(chan string)

	go func ()  {
		chan1<-10
	}()
	go func ()  {
		chan2<-"poong"
	}()

	for i:= 0;i<2; i++{
		select{
		case chan1Val:=<-chan1:
		fmt.Println("received data from chan1",chan1Val)
		case chan2Val:=<-chan2:
		fmt.Println("received data from chan2",chan2Val)

		}
	}



	emailChan:=make(chan string,100)
	done :=make(chan bool)

	go emailSender(emailChan,done)

	for i := 0; i < 10; i++ {

		emailChan<-fmt.Sprintf("%d@example.com",i)
		
	}

	

	close(emailChan)

	fmt.Println("done sending")
<-done



	



// //    done:=make(chan bool)

//    go task(done)

//    <-done
// 	result:=make(chan int)

// 	go sum(result,4,5)

//     res:=<-result

	// fmt.Println(res)


}