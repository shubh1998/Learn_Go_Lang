package main

import "fmt"

// named function
func add(a, b int) int {
	return a + b
}

// multiple return values from a function
func getLanguages() (string, string, bool) {
	return "golang", "javascript", true
}

// higher order function: function that returns another function
func processIt() func(a int) int {
	return func(a int) int {
		return 4
	}
}

// function inside a function (closure)
func processFunctionInsideFunction() {
	// inner function
	double := func(x int) int {
		return x * 2
	}

	result := double(5)
	fmt.Println("Doing double of 5 inside processFunctionInsideFunction")
	fmt.Println("Result of inner function:", result)
}

func main() {
	returnedFn := processIt()
	val := returnedFn(4)
	fmt.Println("processIt() Higher order function called", val)
	processFunctionInsideFunction()

	lang1, lang2, _ := getLanguages()
	fmt.Println("multiple returns from getLanguages function========", lang1, lang2)

	result := add(3, 5)
	fmt.Println("Sum of 3 and 5 =", result)
}
