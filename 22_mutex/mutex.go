package main

import (
	"fmt"
	"sync"
)

/*
Mutex (short for "mutual exclusion") is a synchronization primitive that provides exclusive access to a shared resource.

A mutex allows only one goroutine to access a critical section of code at a time, preventing race
conditions and ensuring data integrity when multiple goroutines access shared resources.
*/

/*
In the example below, we have a `post` struct with a `views` field that multiple goroutines will increment.
We use a `sync.WaitGroup` to wait for all goroutines to finish, and we would typically use a `sync.Mutex` to
protect the critical section where `views` is incremented.
If we don't use a mutex, we may encounter a race condition where multiple goroutines read and write
to `views` simultaneously, leading to incorrect results of views instead of 100, we will get incorrect
values due to race conditions.
*/

type post struct {
	views int
	mu    sync.Mutex
}

func (p *post) inc(wg *sync.WaitGroup) {
	defer func() {
		p.mu.Unlock()
		wg.Done()
	}()

	p.mu.Lock()
	p.views += 1
}

func main() {
	var wg sync.WaitGroup
	myPost := post{views: 0}

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go myPost.inc(&wg)

	}

	wg.Wait()
	fmt.Println(myPost.views)
}
