package main

import "fmt"

/*
"comparable" are predeclared type constraints in Go generics.
it is an interface that is implemented by all comparable types (booleans, numbers,
strings, pointers, channels, arrays of comparable types, structs whose fields are all
comparable types).
*/
func printSlice[T comparable, V string](items []T, name V) {
	for _, item := range items {
		fmt.Println("print slice (with generic type) ====", item, name)
	}
}

// Method to iterate string slice without generic parameter
func printStringSlice(items []string) {
	for _, item := range items {
		fmt.Println("print string slice (Without generics) ====", item)
	}
}

// Struct of Stack (LIFO) data structure with generic type

// "interface{}" => Equivalent to "any"
// "any" accepts any kind of data type and value
type stack[T any] struct {
	elements []T
}

func main() {
	myStack := stack[string]{
		elements: []string{"golang"},
	}
	fmt.Println("mystack =======", myStack)

	names := []string{"golang", "typescript"}
	printStringSlice(names)

	nums := []int{1, 2, 3}

	vals := []bool{true, false, true}

	printSlice(vals, "john")
	printSlice(nums, "doe")
	printSlice(names, "alice")
}
