package main

import (
	"fmt"
	"sync"
)

type post struct {
	views int 
	mu sync.Mutex
}

func (p *post) inc(wg *sync.WaitGroup) {
	defer func ()  {
		wg.Done()
		p.mu.Unlock()
	}()
	p.mu.Lock()
	p.views++

}
func main() {
	var wq sync.WaitGroup


	mypost := post{views: 0}
	for i:=0; i<100;i++{
		wq.Add(1)

   go mypost.inc(&wq)
	}
wq.Wait()

	fmt.Println(mypost.views)

}