package main

import "fmt"

// variadic function: a function that can take variable with N number of arguments
// same as REST operator in JavaScript
func sum(nums ...int) int {
	total := 0

	for _, num := range nums {
		total = total + num
	}

	return total
}

func main() {
	nums := []int{3, 4, 5, 6}
	// using variadic function with slice of integers, we need to use ... to unpack or spread the slice
	// same as SPREAD operator in JavaScript
	result := sum(nums...)
	fmt.Println("Sum of numbers in slice", nums, "using variadic function is", result)
}
