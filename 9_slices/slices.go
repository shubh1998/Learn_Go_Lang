package main

import (
	"fmt"
	"slices"
)

/*
slice are the type of dynamic array with variable length and capacity
- length: number of elements in the slice
- capacity: total space allocated for the slice (can be larger than length)
- zero value of a slice is nil (length and capacity are 0)

when to use slices?
- when you need a dynamic array that can grow/shrink
- when you want to pass around a portion of an array without copying it

- most used construct in go
- useful methods are append, copy, len, cap
*/

func main() {
	// uninitialized slice is nil
	var nums []int
	fmt.Println("Check slice is nil nums:", nums == nil)
	fmt.Println("Length of slice nums:", len(nums))
	var nums2 [10]int

	nums2[0] = 3
	nums2[1] = 5
	fmt.Println(nums2)
	fmt.Println("Capacity of slice nums2:", cap(nums2))
	fmt.Println("Length of slice nums2:", len(nums2))

	var numsSlice1 = make([]int, 0, 5)
	// capacity -> maximum numbers of elements can fit
	fmt.Println("Capacity of slice numsSlice1:", cap(numsSlice1))
	fmt.Println("Check slice is nil numsSlice1:", numsSlice1 == nil)

	// Shortjand declaration for slice
	newNums := []int{}
	newNums = append(newNums, 1)
	newNums = append(newNums, 2)
	fmt.Println("New nums slice:", newNums)

	// Creating slice using make() function and copying elements from another slice
	var numsUsingMake = make([]int, 0, 5)
	numsUsingMake = append(numsUsingMake, 2)
	numsUsingMake = append(numsUsingMake, 5)
	var numsUsingMake2 = make([]int, len(numsUsingMake))
	// numsUsingMake = append(numsUsingMake, 8)
	// // copy function
	copy(numsUsingMake2, numsUsingMake)
	fmt.Println("Copied slice numsUsingMake:", numsUsingMake, numsUsingMake2)

	// slice operator
	var numsWithSliceOp = []int{1, 2, 3, 4, 5}
	fmt.Println(numsWithSliceOp[0:1]) // from index 0 to 1 (excluding index 1)
	fmt.Println(numsWithSliceOp[:2])  // from start to index 2 (excluding index 2)
	fmt.Println(numsWithSliceOp[1:])  // from index 1 to end of slice

	// Check Slices equality
	var slice1 = []int{1, 2, 3}
	var slice2 = []int{1, 2, 4}
	var slice3 = []int{1, 2, 3}
	fmt.Println("Slices 1, 2 are equal : ", slices.Equal(slice1, slice2))
	fmt.Println("Slices 1, 3 are equal : ", slices.Equal(slice1, slice3))

	// 2d slices
	var twoDSlice = [][]int{{1, 2, 3}, {4, 5, 6}}
	fmt.Println("2D slice:", twoDSlice)

}
