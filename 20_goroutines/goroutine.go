package main

import (
	"fmt"
	"sync"
)

/*
Goroutines are lightweight threads managed by the Go runtime. They allow you to run functions concurrently,
making it easier to perform tasks in parallel and improve the performance of your applications.

In the example above, we define a function `task` that takes an `id` and a pointer to a `sync.WaitGroup`.
The `WaitGroup` is used to wait for all goroutines to finish before the main function exits.
If we don't use a `WaitGroup`, the main function might exit before the goroutines have a chance to
complete their tasks, leading to unpredictable behavior.

In the `main` function, we create a `WaitGroup` and start multiple goroutines to execute the `task`
function concurrently. Each goroutine will print its task ID, and the main function will wait for all
tasks to complete before exiting.
*/

func task(id int, w *sync.WaitGroup) {
	/*
		Mark the task as done when the function returns
		`defer` is used to ensure that `w.Done()` is called even if the function exits
		early due to an error or panic.
		`defer` statements are kind of finally blocks in other languages, they are executed
		at the end of the function, just before the function returns.
		We can have multiple defer statements in a function, and they will be executed in LIFO (Last In, First Out) order.
		`defer` is useful for releasing resources, closing files, or unlocking mutexes.
		We need to call defer as soon as we add to the WaitGroup, otherwise if we forget to call defer, the WaitGroup will never be done and the main function will wait forever, causing a deadlock.
	*/
	defer w.Done()
	fmt.Println("doing task and printing task ID :", id)
}

func main() {
	var wg sync.WaitGroup

	for i := 0; i <= 10; i++ {
		/*
			Increment the WaitGroup counter for each goroutine we start
			This tells the WaitGroup that we have one more task to wait for. If we forget to call
			`wg.Add(1)`, the WaitGroup will not know that there is a new task to wait for, and it
			will think that all tasks are done, causing the main function to exit before the goroutines
			have a chance to complete their tasks.
		*/
		wg.Add(1)
		// The `go` keyword is used to start a new goroutine, which is a lightweight thread of
		// execution that runs a function concurrently with other parts of the program.
		go task(i, &wg)
	}

	wg.Wait()
}
