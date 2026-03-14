package main

import "fmt"

func cliInput() {
	// ─────────────────────────────────────────────────────────────
	// 1. fmt.Scan
	//    - Reads space/newline separated values one by one
	//    - Does NOT care about newlines — just splits on whitespace
	//    - You can type values on same line OR different lines
	// ─────────────────────────────────────────────────────────────
	fmt.Println("=== fmt.Scan ===")
	fmt.Print("Enter your name: ")
	var name1 string
	fmt.Scan(&name1) // waits for one word, stops at space or newline
	fmt.Println("Hello,", name1)

	// ─────────────────────────────────────────────────────────────
	// 2. fmt.Scanln
	//    - Reads values from a SINGLE line only
	//    - Stops reading when it hits a newline (Enter key)
	//    - If you press Enter early, remaining vars get zero values
	// ─────────────────────────────────────────────────────────────
	fmt.Println("\n=== fmt.Scanln ===")
	fmt.Print("Enter name and age on one line (e.g. Alice 25): ")
	var name2 string
	var age2 int
	fmt.Scanln(&name2, &age2) // reads "Alice 25" — both from ONE line
	fmt.Printf("Name: %s, Age: %d\n", name2, age2)

	// ─────────────────────────────────────────────────────────────
	// 3. fmt.Scanf
	//    - Reads input matching an EXACT format pattern
	//    - Like a template — input must match the pattern you define
	//    - The literal characters in the format (e.g. '/') MUST be
	//      present in the input, otherwise parsing stops/fails
	//    - Most precise/strict of the three
	// ─────────────────────────────────────────────────────────────
	fmt.Println("\n=== fmt.Scanf ===")
	fmt.Print("Enter date in DD/MM/YYYY format (e.g. 14/03/2024): ")
	var day, month, year int
	fmt.Scanf("%d/%d/%d", &day, &month, &year) // '/' separators must be present exactly
	fmt.Printf("Day: %d, Month: %d, Year: %d\n", day, month, year)

	// ─────────────────────────────────────────────────────────────
	// 4. Reading into an Array using fmt.Scan in a loop
	//    - Go arrays are fixed size, so we know how many to read
	//    - Loop through each index and scan one value at a time
	// ─────────────────────────────────────────────────────────────
	fmt.Println("\n=== Array Input with fmt.Scan ===")
	var arr [5]int
	fmt.Print("Enter 5 numbers separated by spaces: ")
	for i := 0; i < len(arr); i++ {
		fmt.Scan(&arr[i]) // reads one number per iteration into arr[i]
	}
	fmt.Println("You entered:", arr)

	// ─────────────────────────────────────────────────────────────
	// DIFFERENCE SUMMARY:
	//
	//  fmt.Scan   → splits on ANY whitespace (space, tab, newline)
	//               most flexible, doesn't care about line breaks
	//
	//  fmt.Scanln → reads from ONE line only
	//               stops as soon as Enter is pressed
	//               safe when you want exactly one line of input
	//
	//  fmt.Scanf  → strict format matching (like a template)
	//               input must match your pattern exactly
	//               great when input has a specific structure
	// ─────────────────────────────────────────────────────────────
}

func main() {
	cliInput()
}
