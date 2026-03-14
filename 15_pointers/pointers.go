package main

import "fmt"

/*
In Go, when you pass a variable to a function, it is passed by value, which means that a copy of the
variable is created and passed to the function. This means that any changes made to the variable inside
the function will not affect the original variable outside the function.

However, if you want to change the value of a variable inside a function and have that change reflected
outside the function, you can pass a pointer to the variable instead. A pointer is a variable that holds
the memory address of another variable. By passing a pointer to a variable, you can modify the value at
that memory address, which will affect the original variable outside the function.

In the example above, we have a function called changeNum that takes an integer as an argument. If we
call this function with a variable num, it will not change the value of num outside the function because
it is passed by value. However, if we change the function to take a pointer to an integer (i.e., *int),
we can modify the value of num inside the function, and that change will be reflected outside the
function when we call it with &num (the address of num).
*/

// by value
func changeNumByValue(num int) {
	num = 2
	fmt.Println("num1 Value In changeNumByValue function = ", num)
}

// by reference
func changeNumByReference(num *int) {
	*num = 5
	fmt.Println("num2 Value In changeNumByReference function = ", *num)
}

func main() {
	num1 := 10
	num2 := 15
	fmt.Println("Before changeNumByValue in main, num1 =", num1, "and num2 =", num2)
	changeNumByValue(num1)
	fmt.Println("After changeNumByValue in main =", num1)

	changeNumByReference(&num2)
	// fmt.Println("Memory address of num1 in main =", &num1)
	fmt.Println("After changeNumByReference in main =", num2)

}
