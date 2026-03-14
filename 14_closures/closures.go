package main

import (
	"fmt"
	"time"
)

// Closure: a function that can access variables from its outer scope even after
// the outer function has finished executing

// Example of closure: counter function that returns a function which increments a count variable
func counter() func() int {
	var count int = 0

	return func() int {
		count += 1
		return count
	}

}

func main() {
	increment := counter()

	for i := 0; i < 5; i++ {
		fmt.Println(increment())
		time.Sleep(500 * time.Millisecond)
	}
}
