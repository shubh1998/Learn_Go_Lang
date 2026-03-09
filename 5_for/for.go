package main

import "fmt"

// for -> only construct in go for looping
func main() {
	// while loop
	i := 1
	for i <= 3 {
		fmt.Println("while loop==", i)
		i = i + 1
	}

	// classic for loop
	for i := 0; i <= 5; i++ {
		if i == 2 {
			continue
		} else if i == 4 {
			break
		}
		fmt.Println("classic for loop==", i)
	}

	// 1.22 range
	for i := range 11 {
		fmt.Println("range == ", i)
	}

	// infinite loop
	// for {
	// 	println("1")
	// }
}
