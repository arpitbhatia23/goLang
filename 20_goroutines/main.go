package main

import (
	"fmt"
	"sync"
)

func task(id int ,w *sync.WaitGroup) {
	defer w.Done()
	fmt.Println("doing task",id)
}
func main() {

	var wq sync.WaitGroup

	for i:=0;i<= 10 ;i++{
		wq.Add(1)
		go task(i  , &wq)

		// go func (i int)  {
		// 	fmt.Println(i)
		// }(i)
		wq.Wait()
	}


	// time.Sleep(time.Second*1)
}