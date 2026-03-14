package main

import "fmt"

// iterating over data structures
func main() {
	nums := []int{6, 7, 8}

	for i, num := range nums {
		fmt.Println("index === ", i, "and present number === ", num)
	}

	newMap := map[string]string{"first_name": "john", "last_name": "doe"}

	for key, value := range newMap {
		fmt.Printf("{%s : %s}\n", key, value)
	}

	// unicode code point rune
	// starting byte of rune
	// 300 -> 1 byte , 2 byte
	myStr := "golang"
	for index, char := range myStr {
		fmt.Println("index of character === ", index, "and present character === ", string(char))
	}

}
