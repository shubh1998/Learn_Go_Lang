package main

import "fmt"

// When we can user arrays?
// - fixed size, that is predictable
// - Memory optimization
// - Constant time access
func arrayPractice() {
	// zeroed values: for int it is 0, string it is "", bool it is false
	var nums [4]int
	nums[0] = 1
	fmt.Println("Accessing array element at index 0:", nums[0])
	fmt.Println("Array:", nums)

	// array length
	fmt.Println("Array length:", len(nums))

	var booleanArray [4]bool
	booleanArray[2] = true
	fmt.Println("Boolean array:", booleanArray)

	var name = [4]string{"Hi", "Go Lang"}
	name[2] = "Developers"
	fmt.Println("Name array:", name)

	// to declare it in single line
	numsArray := [3]int{1, 2, 3}
	fmt.Println("Nums array:", numsArray)

	// 2d arrays
	nums2D := [2][2]int{{3, 4}, {5, 6}}
	fmt.Println("2D array:", nums2D)

	// Compiler count size array automatically without specifying size of it and zeroed values
	numsAuto := [...]int{1, 2, 3, 4}
	fmt.Println("Auto-sized array:", numsAuto)
}

func main() {
	arrayPractice()
}
