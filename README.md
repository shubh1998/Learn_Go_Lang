# Go Lang — Complete Reference Guide
### From Basics to Advanced | Interview Questions | Built-in Methods & Packages

---

## Table of Contents
- [Go Lang — Complete Reference Guide](#go-lang--complete-reference-guide)
    - [From Basics to Advanced | Interview Questions | Built-in Methods \& Packages](#from-basics-to-advanced--interview-questions--built-in-methods--packages)
  - [Table of Contents](#table-of-contents)
  - [1. What is Go?](#1-what-is-go)
  - [2. Basic Concepts](#2-basic-concepts)
    - [2.1 Hello World](#21-hello-world)
    - [2.2 Variables](#22-variables)
    - [2.3 Data Types](#23-data-types)
    - [2.4 Constants](#24-constants)
    - [2.5 Operators](#25-operators)
    - [2.6 Control Flow — if / else](#26-control-flow--if--else)
    - [2.7 Control Flow — switch](#27-control-flow--switch)
    - [2.8 Control Flow — for loop](#28-control-flow--for-loop)
    - [2.9 Arrays](#29-arrays)
    - [2.10 Slices](#210-slices)
    - [2.11 Maps](#211-maps)
    - [2.12 Structs](#212-structs)
    - [2.13 Pointers](#213-pointers)
    - [2.14 Functions](#214-functions)
    - [2.15 Closures](#215-closures)
    - [2.16 Defer](#216-defer)
    - [2.17 Panic and Recover](#217-panic-and-recover)
    - [2.18 Error Handling](#218-error-handling)
  - [3. Intermediate Concepts](#3-intermediate-concepts)
    - [3.1 Methods](#31-methods)
    - [3.2 Interfaces](#32-interfaces)
    - [3.3 Goroutines](#33-goroutines)
    - [3.4 Channels](#34-channels)
    - [3.5 sync Package — WaitGroup, Mutex, Once](#35-sync-package--waitgroup-mutex-once)
    - [3.6 Generics (Go 1.18+)](#36-generics-go-118)
    - [3.7 Reflection](#37-reflection)
    - [3.8 Context Package](#38-context-package)
    - [3.9 Goroutine Patterns](#39-goroutine-patterns)
  - [4. Advanced Concepts](#4-advanced-concepts)
    - [4.1 Memory Management \& Garbage Collection](#41-memory-management--garbage-collection)
    - [4.2 Goroutine Scheduler (GMP Model)](#42-goroutine-scheduler-gmp-model)
    - [4.3 Race Conditions \& Race Detector](#43-race-conditions--race-detector)
    - [4.4 Testing](#44-testing)
    - [4.5 Go Modules](#45-go-modules)
    - [4.6 Build Tags](#46-build-tags)
    - [4.7 CGO](#47-cgo)
    - [4.8 Profiling](#48-profiling)
  - [5. Built-in Functions](#5-built-in-functions)
  - [6. Built-in Packages \& Modules](#6-built-in-packages--modules)
    - [6.1 `fmt` — Formatted I/O](#61-fmt--formatted-io)
    - [6.2 `strings` — String Operations](#62-strings--string-operations)
    - [6.3 `strconv` — String Conversions](#63-strconv--string-conversions)
    - [6.4 `math` — Mathematics](#64-math--mathematics)
    - [6.5 `os` — Operating System Interface](#65-os--operating-system-interface)
    - [6.6 `io` and `io/ioutil` — I/O Utilities](#66-io-and-ioioutil--io-utilities)
    - [6.7 `encoding/json` — JSON](#67-encodingjson--json)
    - [6.8 `net/http` — HTTP Client \& Server](#68-nethttp--http-client--server)
    - [6.9 `database/sql` — SQL Database](#69-databasesql--sql-database)
    - [6.10 `time` — Time and Duration](#610-time--time-and-duration)
    - [6.11 `sort` — Sorting](#611-sort--sorting)
    - [6.12 `errors` — Error Handling](#612-errors--error-handling)
    - [6.13 `sync/atomic` — Atomic Operations](#613-syncatomic--atomic-operations)
    - [6.14 `log` — Logging](#614-log--logging)
    - [6.15 `regexp` — Regular Expressions](#615-regexp--regular-expressions)
    - [6.16 `path/filepath` — File Path Manipulation](#616-pathfilepath--file-path-manipulation)
    - [6.17 `bufio` — Buffered I/O](#617-bufio--buffered-io)
    - [6.18 `crypto` — Cryptography](#618-crypto--cryptography)
    - [6.19 `encoding/base64` — Base64](#619-encodingbase64--base64)
    - [6.20 `flag` — Command-Line Flags](#620-flag--command-line-flags)
    - [6.21 `os/exec` — Running External Commands](#621-osexec--running-external-commands)
    - [6.22 Other Notable Packages](#622-other-notable-packages)
  - [7. Interview Questions — Basic](#7-interview-questions--basic)
  - [8. Interview Questions — Intermediate](#8-interview-questions--intermediate)
  - [9. Interview Questions — Advanced](#9-interview-questions--advanced)
  - [Quick Reference — Key Concepts Summary](#quick-reference--key-concepts-summary)

---

---

## 1. What is Go?

**Simple Definition:** Go (also called Golang) is a free, open-source programming language made by Google. It is statically typed (you must declare types) and compiled (converted directly to machine code), making it fast like C but as easy to read as Python.

**Created by:** Robert Griesemer, Rob Pike, Ken Thompson at Google (2007, publicly released 2009).

**Key philosophy:** "Less is more" — Go intentionally keeps the language small and simple.

**Pros of Go Lang:**
1. Excellent Concurrency Support
2. Simplicity and Readability
3. Fast Compilation
4. Strong Standard Library
5. Cross-Platform Support
6. Built-in Garbage Collection

**Cons of Go Lang**
1. Lack of Generics (until Go 1.18)
2. Limited Library Ecosystem (compared to languages like Python or JavaScript)
3. No Support for GUI Development
4. Verbose Error Handling
5. Limited Functional Programming Features


**Why Go Lang?**
1. Performance: Go is a compiled language, which means it can offer performance comparable to C or C++. This makes it suitable for high-performance applications.
2. Concurrency: Go has built-in support for concurrent programming with goroutines and channels, making it easier to write concurrent and parallel code.
3. Simplicity: Go's syntax is clean and straightforward, which can lead to faster development and easier maintenance.
4. Strong Standard Library: Go comes with a powerful standard library that provides a wide range of functionalities, reducing the need for third-party libraries.
5. Cross-Platform: Go can be compiled to run on various platforms, including Windows, macOS, and Linux, making it versatile for different development environments.
6. Growing Community: Go has a rapidly growing community and ecosystem, which means more resources, libraries, and tools are becoming available over time.

Overall, Go is a great choice for developers looking for a language that offers performance, simplicity, and strong concurrency support.

---

## 2. Basic Concepts

---

### 2.1 Hello World

```go
package main  // every Go file must belong to a package; 'main' is the special entry-point package

import "fmt"  // import the 'fmt' package which provides printing and formatting functions

func main() {                    // main() is where Go starts execution — every program must have this
    fmt.Println("Hello, World!") // Println prints the text to the console followed by a new line
}
```

**Simple Definition:** Every Go program starts with `package main` and execution begins from the `main()` function. `import "fmt"` brings in the format package for printing.

---

### 2.2 Variables

**Simple Definition:** A variable is a named container that stores a value. In Go, every variable has a fixed type.

```go
// Method 1: var keyword with explicit type — you declare the variable name AND its type
var name string = "Alice"
var age  int    = 25

// Method 2: var with type inference — Go automatically figures out the type from the value
var city = "Delhi"

// Method 3: short variable declaration using ':=' — shorthand for declare + assign (only inside functions)
country := "India"

// Method 4: declare multiple variables in one line
var x, y int = 10, 20

// Zero values — if you declare a variable without assigning, Go gives it a safe default
var i int     // int zero value is 0
var f float64 // float64 zero value is 0.0
var b bool    // bool zero value is false
var s string  // string zero value is "" (empty string)
```

| Type      | Zero Value |
|-----------|-----------|
| int       | 0         |
| float64   | 0.0       |
| bool      | false     |
| string    | ""        |
| pointer   | nil       |
| slice/map | nil       |

---

### 2.3 Data Types

**Simple Definition:** Data types tell Go what kind of value a variable holds, so it knows how much memory to use and what operations are allowed.

```go
// Integer types — signed (can be negative) and unsigned (only positive)
int, int8, int16, int32, int64         // signed: int8 holds -128 to 127, int64 holds very large numbers
uint, uint8, uint16, uint32, uint64, uintptr  // unsigned: only zero and positive numbers

// Float types — numbers with decimal points
float32, float64  // float64 is the most commonly used (more precision)

// Complex types — numbers with real and imaginary parts (e.g., 3+2i)
complex64, complex128

// Boolean — holds only true or false
bool

// String — a sequence of characters (text)
string

// Byte — an alias for uint8, used to represent a single raw byte of data
byte

// Rune — an alias for int32, used to represent a single Unicode character (like 'A', '界', '😊')
rune
```

---

### 2.4 Constants

**Simple Definition:** A constant is a value that will never change during the program's lifetime. Once set, it cannot be reassigned.

```go
const Pi = 3.14159       // Pi is a constant — its value is fixed and can never be changed
const AppName = "MyApp" // string constant for the application name

// Group multiple constants together inside a const() block for cleaner code
const (
    StatusOK       = 200 // HTTP status 200 means the request was successful
    StatusNotFound = 404 // HTTP status 404 means the resource was not found
)

// iota — a built-in counter that resets to 0 in each const block and increments by 1
type Direction int
const (
    North Direction = iota // iota starts at 0, so North = 0
    East                   // iota becomes 1, so East = 1
    South                  // iota becomes 2, so South = 2
    West                   // iota becomes 3, so West = 3
)

// iota combined with bit-shift operator to define memory size constants
const (
    KB = 1 << (10 * (iota + 1)) // 1 shifted left 10 bits = 1024 bytes
    MB                           // 1 shifted left 20 bits = 1,048,576 bytes
    GB                           // 1 shifted left 30 bits = 1,073,741,824 bytes
)
```

---

### 2.5 Operators

**Simple Definition:** Operators are symbols that perform operations on values (like math or comparisons).

```go
// Arithmetic
+  -  *  /  %

// Comparison
==  !=  <  >  <=  >=

// Logical
&&  ||  !

// Bitwise
&  |  ^  <<  >>  &^

// Assignment
=  +=  -=  *=  /=  %=  &=  |=  ^=  <<=  >>=

// Address & Dereference (Pointer)
&  *
```

---

### 2.6 Control Flow — if / else

**Simple Definition:** `if/else` lets your program make decisions — "if this condition is true, do this; otherwise do that."

```go
age := 18

// if checks the condition; the else if and else handle remaining cases
if age >= 18 {
    fmt.Println("Adult")       // runs when age is 18 or more
} else if age >= 13 {
    fmt.Println("Teenager")    // runs when age is between 13 and 17
} else {
    fmt.Println("Child")       // runs when age is below 13
}

// if with an initialization statement — 'score' is only available inside this if/else block
if score := getScore(); score > 90 {
    fmt.Println("Excellent")   // runs when score is above 90
} else {
    fmt.Println("Score:", score) // runs otherwise; 'score' is still accessible here
}
```

---

### 2.7 Control Flow — switch

**Simple Definition:** `switch` is a cleaner way to check a variable against many possible values, instead of writing many `if/else` blocks.

```go
day := "Monday"

// switch compares 'day' against each case value
switch day {
case "Monday", "Tuesday", "Wednesday", "Thursday", "Friday":
    fmt.Println("Weekday")  // matches any of the five weekday names
case "Saturday", "Sunday":
    fmt.Println("Weekend")  // matches Saturday or Sunday
default:
    fmt.Println("Unknown")  // runs if no case matched
}

// switch without expression — each case has its own condition, like a cleaner if/else chain
x := 42
switch {
case x < 0:
    fmt.Println("Negative")  // runs if x is less than zero
case x == 0:
    fmt.Println("Zero")      // runs if x equals zero
default:
    fmt.Println("Positive")  // runs if no other case matched
}

// fallthrough — forces execution to continue into the next case even if it doesn't match
switch 1 {
case 1:
    fmt.Println("One")  // this matches and prints "One"
    fallthrough         // then falls through to the next case
case 2:
    fmt.Println("Two") // also prints because of fallthrough above
}
```

---

### 2.8 Control Flow — for loop

**Simple Definition:** A `for` loop repeats a block of code. Go only has one looping keyword: `for`. It can act as a regular loop, a while loop, or an infinite loop.

```go
// Traditional C-style for loop: init ; condition ; post
for i := 0; i < 5; i++ {  // i starts at 0, runs while i < 5, increments i by 1 each iteration
    fmt.Println(i)
}

// While-style loop — only a condition, keeps looping until condition becomes false
n := 1
for n < 100 { // loop body runs as long as n is less than 100
    n *= 2    // multiply n by 2 each iteration (1, 2, 4, 8, 16 ...)
}

// Infinite loop — runs forever unless explicitly stopped with 'break'
for {
    break  // 'break' immediately exits the loop
}

// break and continue inside a loop
for i := 0; i < 10; i++ {
    if i == 3 { continue } // 'continue' skips the rest of this iteration and goes to next
    if i == 7 { break }    // 'break' exits the entire loop when i reaches 7
    fmt.Println(i)
}

// Labeled break — breaks out of a specific outer loop by its label name
outer:
for i := 0; i < 3; i++ {
    for j := 0; j < 3; j++ {
        if j == 1 {
            break outer  // exits the outer for loop entirely, not just the inner one
        }
    }
}
```

---

### 2.9 Arrays

**Simple Definition:** An array is a fixed-size, ordered collection of elements of the same type. The size is part of the type — you cannot change it after creation.

```go
// Declaration — array size is fixed at creation time and is part of its type
var a [5]int               // declares an int array of size 5; all values default to 0: [0 0 0 0 0]
b := [3]string{"Go", "is", "great"} // array with 3 string elements, initialized directly
c := [...]int{1, 2, 3, 4}  // '...' tells the compiler to count the elements and set the size

fmt.Println(len(a))  // len() returns the number of elements in the array — prints 5

// Iterate over array using range — 'i' is the index, 'v' is the value at that index
for i, v := range b {
    fmt.Println(i, v)
}

// Multi-dimensional array — a 2-row, 3-column grid of integers
matrix := [2][3]int{
    {1, 2, 3},  // first row
    {4, 5, 6},  // second row
}
```

---

### 2.10 Slices

**Simple Definition:** A slice is a flexible, resizable window into an underlying array. Unlike arrays, slices can grow and shrink. Most Go code uses slices instead of arrays.

```go
// Create a slice with a literal — like an array but without a fixed size
s := []int{1, 2, 3, 4, 5}
s2 := make([]int, 3)       // make() creates a slice with length=3 and capacity=3, all zeros
s3 := make([]int, 3, 10)   // make() creates a slice with length=3 but capacity=10 (pre-allocated room)

// Slicing — extract a portion of a slice using [low:high] (high is exclusive)
s[1:3]  // elements at index 1 and 2 → [2 3]
s[:2]   // from start up to (not including) index 2 → [1 2]
s[3:]   // from index 3 to the end → [4 5]

// append() — adds elements to a slice; may allocate a new underlying array if capacity is exceeded
s = append(s, 6, 7)              // adds 6 and 7 to the end of s
s = append(s, []int{8, 9}...)    // '...' spreads a slice as individual arguments

// len() returns number of elements; cap() returns the total allocated space in the underlying array
fmt.Println(len(s), cap(s))

// copy() — copies elements from src into dst; returns the number of elements copied
src := []int{1, 2, 3}
dst := make([]int, len(src))  // create destination slice of same size
copy(dst, src)                 // copy all elements from src to dst

// 2D slice — a slice where each element is itself a slice (like a grid)
grid := [][]int{
    {1, 2},  // first row
    {3, 4},  // second row
}

// Nil slice vs empty slice — important difference for JSON marshalling and comparisons
var nilSlice []int              // nil slice: == nil is true, len is 0
emptySlice := []int{}           // empty slice: == nil is false, len is 0
emptySlice2 := make([]int, 0)   // also empty: == nil is false, len is 0
```

**Slice internals:** A slice is a struct with 3 fields: pointer to array, length, capacity.

---

### 2.11 Maps

**Simple Definition:** A map is a collection of key-value pairs, like a dictionary. You look up a value using its unique key.

```go
// Create a map with initial values — key type is string, value type is int
m := map[string]int{"Alice": 30, "Bob": 25}
m2 := make(map[string]int)  // make() creates an empty map ready to use

// Set a new key or update an existing key's value
m["Charlie"] = 35  // adds "Charlie" with value 35
m["Alice"] = 31    // updates "Alice" value from 30 to 31

// Get a value by key — returns the value, or zero (0) if key doesn't exist
age := m["Alice"]

// Comma-ok idiom — use two return values to safely check if a key actually exists
val, ok := m["Dave"] // ok is true if key exists, false if it doesn't

// delete() removes a key-value pair from the map permanently
delete(m, "Bob")

// range iterates over all key-value pairs — NOTE: map iteration order is NOT guaranteed
for key, value := range m {
    fmt.Println(key, value)
}

// len() returns the number of key-value pairs currently in the map
fmt.Println(len(m))

// Nil map — reading from nil map is safe (returns zero value), but writing to it will PANIC
var nilMap map[string]int
fmt.Println(nilMap["x"]) // safe: returns 0, no crash
// nilMap["x"] = 1       // PANIC: cannot assign to a nil map
```

---

### 2.12 Structs

**Simple Definition:** A struct is a collection of named fields grouped together to represent a real-world entity (like a Person with Name, Age, Email).

```go
// Define a struct type — groups related fields into one custom data type
type Person struct {
    Name    string  // field to store the person's name
    Age     int     // field to store the person's age
    Email   string  // field to store the person's email
}

// Create a struct using field names (recommended - order doesn't matter)
p1 := Person{Name: "Alice", Age: 30, Email: "alice@example.com"}
p2 := Person{"Bob", 25, "bob@example.com"} // positional (not recommended — fragile if fields change)
var p3 Person                               // zero-value struct: Name="", Age=0, Email=""

// Access or modify individual fields using the dot '.' operator
fmt.Println(p1.Name)  // prints "Alice"
p1.Age = 31           // updates the Age field directly

// Pointer to struct — '&' gives the memory address of the struct
p := &Person{Name: "Carol", Age: 28}
p.Age = 29  // Go auto-dereferences the pointer: p.Age is shorthand for (*p).Age

// Anonymous struct — a one-off struct without giving it a reusable name
anon := struct {
    X, Y int  // two int fields inside this temporary struct
}{X: 10, Y: 20}

// Struct embedding — include Person inside Employee to inherit its fields and methods
type Employee struct {
    Person           // embedded struct (no field name — its fields are "promoted" to Employee)
    Company string   // Employee-specific field
    Salary  float64  // Employee-specific field
}
e := Employee{
    Person:  Person{Name: "Dave", Age: 35},  // initialize the embedded Person
    Company: "Google",
    Salary:  100000,
}
fmt.Println(e.Name)  // promoted field — access Person.Name directly via Employee

// Struct tags — metadata strings attached to fields, read by reflection (e.g. encoding/json)
type User struct {
    ID    int    `json:"id"`              // serializes to JSON key "id"
    Name  string `json:"name"`            // serializes to JSON key "name"
    Email string `json:"email,omitempty"` // omitempty: skip this field in JSON if value is empty
}
```

---

### 2.13 Pointers

**Simple Definition:** A pointer stores the memory address of another variable. Instead of copying the value, you pass the location — useful when you want a function to modify the original variable.

```go
x := 42
p := &x          // '&x' takes the memory address of x; p is a pointer of type *int
fmt.Println(*p)  // '*p' dereferences the pointer — reads the value stored at that address (42)
*p = 100         // write through the pointer — changes x's actual value to 100
fmt.Println(x)   // prints 100 because we modified x's memory via the pointer

// new() allocates memory for the type, sets it to zero value, and returns a pointer
ptr := new(int)  // allocates an int set to 0; ptr is of type *int
*ptr = 5         // dereference and set the value to 5

// Passing a pointer to a function lets the function modify the original variable
func increment(n *int) {
    *n++  // dereference n to get the value, then increment it at the source
}
increment(&x)  // pass the address of x so the function can modify it

// NOTE: Go does NOT support pointer arithmetic like C/C++ (no p++ or p+1)
```

---

### 2.14 Functions

**Simple Definition:** A function is a named, reusable block of code that does a specific job. You give it inputs (parameters), it does work, and optionally returns outputs.

```go
// Basic function — takes two ints as input and returns their sum as an int
func add(a, b int) int {
    return a + b  // 'return' sends the result back to the caller
}

// Multiple return values — Go functions can return more than one value at once
func divide(a, b float64) (float64, error) {  // returns result AND an error value
    if b == 0 {
        return 0, errors.New("division by zero")  // return early with an error when b is zero
    }
    return a / b, nil  // nil means no error — operation was successful
}

// Named return values — give the return variables names directly in the function signature
func minMax(arr []int) (min, max int) {  // 'min' and 'max' are declared as return variables
    min, max = arr[0], arr[0]  // initialize both to the first element
    for _, v := range arr[1:] {
        if v < min { min = v }  // update min when a smaller value is found
        if v > max { max = v }  // update max when a larger value is found
    }
    return // "naked" return — returns the current values of named variables min and max
}

// Variadic function — '...int' means this function accepts any number of int arguments
func sum(nums ...int) int {  // inside the function, nums is a []int slice
    total := 0
    for _, n := range nums {
        total += n
    }
    return total
}
sum(1, 2, 3)               // pass individual arguments
sum([]int{4, 5, 6}...)     // '...' unpacks/spreads a slice into individual arguments

// First-class functions — in Go, functions are values that can be stored in variables
fn := func(x int) int { return x * x }  // anonymous function that squares a number
fmt.Println(fn(5))                       // call function through the variable — prints 25

// Higher-order function — a function that receives another function as a parameter
func apply(nums []int, f func(int) int) []int {
    result := make([]int, len(nums))
    for i, n := range nums {
        result[i] = f(n)  // call the passed-in function on each element
    }
    return result
}

// IIFE — Immediately Invoked Function Expression: define a function and call it right away
result := func(a, b int) int { return a + b }(3, 4)  // creates and immediately calls with 3, 4
```

---

### 2.15 Closures

**Simple Definition:** A closure is a function that "remembers" and can access variables from the outer scope even after the outer function has returned. It closes over those variables.

```go
// counter() returns an inner function that keeps its own private 'count' alive between calls
func counter() func() int {
    count := 0            // 'count' is defined in the outer scope
    return func() int {
        count++           // each call to the inner function increments the shared 'count'
        return count
    }
}

c := counter()        // c holds a closure with its own separate 'count' variable
fmt.Println(c())     // prints 1
fmt.Println(c())     // prints 2 — count persists between calls
fmt.Println(c())     // prints 3

c2 := counter()      // c2 is a completely separate closure — has its own fresh count
fmt.Println(c2())    // prints 1 — independent from c

// makeAdder is a factory function that creates custom adder functions using closures
func makeAdder(x int) func(int) int {
    return func(y int) int {
        return x + y  // 'x' is captured from makeAdder's scope and remembered
    }
}
add5 := makeAdder(5)    // add5 is a function that adds 5 to whatever you pass
fmt.Println(add5(3))    // prints 8 (5 + 3)
fmt.Println(add5(10))   // prints 15 (5 + 10)
```

---

### 2.16 Defer

**Simple Definition:** `defer` schedules a function call to run just before the current function returns. Deferred calls run in LIFO (last-in, first-out) order. Most commonly used for cleanup (closing files, releasing locks).

```go
func readFile(path string) {
    f, err := os.Open(path)  // open the file; returns a file handle and an error
    if err != nil {
        log.Fatal(err)  // log the error and exit if file couldn't be opened
    }
    defer f.Close()  // schedule f.Close() to run when readFile() returns — guarantees cleanup

    // ... read from f
}

// Multiple defers run in LIFO order (last scheduled runs first)
func deferOrder() {
    defer fmt.Println("first")   // this is scheduled first but runs LAST
    defer fmt.Println("second")  // scheduled second, runs SECOND
    defer fmt.Println("third")   // scheduled last, runs FIRST
    fmt.Println("executing")     // this runs normally before any defers
}
// Output order: executing, third, second, first

// Common pitfall: defer inside a loop captures the loop variable by reference
for i := 0; i < 3; i++ {
    i := i           // shadow 'i' with a new variable so each defer gets its own copy
    defer fmt.Println(i)
}
```

---

### 2.17 Panic and Recover

**Simple Definition:**
- `panic` immediately stops the normal flow of a function and begins unwinding — like throwing an exception.
- `recover` catches a panic inside a deferred function, preventing the program from crashing.

```go
// panic stops normal execution immediately and starts unwinding the call stack
func mustPositive(n int) int {
    if n <= 0 {
        panic(fmt.Sprintf("expected positive, got %d", n))  // crash with a descriptive message
    }
    return n
}

// recover() catches a panic and prevents the program from crashing
// IMPORTANT: recover() only works when called inside a deferred function
func safeDiv(a, b int) (result int, err error) {
    defer func() {
        if r := recover(); r != nil {  // r holds the value passed to panic()
            err = fmt.Errorf("recovered panic: %v", r)  // convert panic into a normal error
        }
    }()
    return a / b, nil  // this will panic if b is 0 (integer divide by zero)
}

result, err := safeDiv(10, 0)
// err will be: "recovered panic: runtime error: integer divide by zero"
```

---

### 2.18 Error Handling

**Simple Definition:** Go does not have exceptions. Instead, functions return an `error` value as the last return value. The caller checks it explicitly — this makes error handling visible and intentional.

```go
import "errors"

// Creating errors — two common ways to make an error value
err1 := errors.New("something went wrong")       // creates a simple error with a fixed message
err2 := fmt.Errorf("user %s not found", username) // creates a formatted error message

// Custom error type — implement the error interface to add extra context fields
type ValidationError struct {
    Field   string  // which field failed validation
    Message string  // what went wrong
}
func (e *ValidationError) Error() string {
    // Error() method makes ValidationError satisfy the built-in 'error' interface
    return fmt.Sprintf("validation error: %s - %s", e.Field, e.Message)
}

// Checking errors — always check if err is nil before using the returned value
val, err := strconv.Atoi("abc")  // try to convert string to int; fails here
if err != nil {
    fmt.Println("Error:", err)  // handle the error before proceeding
    return
}

// errors.Is() — checks if a specific sentinel error is anywhere in the error chain
var ErrNotFound = errors.New("not found")
if errors.Is(err, ErrNotFound) { ... }

// errors.As() — checks if the error or any wrapped error matches a specific type
var valErr *ValidationError
if errors.As(err, &valErr) {
    fmt.Println("Field:", valErr.Field)  // extract the concrete error type to inspect it
}

// Wrapping errors (Go 1.13+) — add context while keeping the original error accessible
err = fmt.Errorf("fetching user: %w", originalErr)  // %w wraps originalErr inside this new error
// errors.Unwrap(err) can retrieve the original wrapped error
```

---

---

## 3. Intermediate Concepts

---

### 3.1 Methods

**Simple Definition:** A method is a function with a special receiver — it belongs to a type. You call it on a value of that type. Go uses methods instead of classes.

```go
type Rectangle struct {
    Width, Height float64  // two float64 fields representing dimensions
}

// Value receiver — 'r' is a COPY of the Rectangle; changes here don't affect the original
func (r Rectangle) Area() float64 {
    return r.Width * r.Height  // calculate and return the area
}

// Pointer receiver — 'r' is a pointer to the Rectangle; changes here DO modify the original
func (r *Rectangle) Scale(factor float64) {
    r.Width *= factor   // multiply Width by factor directly on the original struct
    r.Height *= factor  // multiply Height by factor directly on the original struct
}

rect := Rectangle{Width: 10, Height: 5}
fmt.Println(rect.Area())   // calls value receiver — prints 50
rect.Scale(2)              // calls pointer receiver — modifies rect in place
fmt.Println(rect.Width)    // prints 20 — Width was changed by Scale()

// When to use pointer receiver:
// 1. When the method needs to modify the receiver's fields
// 2. When the struct is large (avoids copying the whole struct)
// 3. When consistency with other methods on the same type matters
```

---

### 3.2 Interfaces

**Simple Definition:** An interface defines a set of method signatures. Any type that has all those methods automatically satisfies the interface — no explicit declaration needed. This is called **implicit satisfaction** or **duck typing**.

```go
// Define an interface — any type that has Area() and Perimeter() methods satisfies Shape
type Shape interface {
    Area() float64       // method signature: takes no args, returns float64
    Perimeter() float64  // method signature: takes no args, returns float64
}

// Circle satisfies Shape implicitly — no 'implements' keyword needed
type Circle struct { Radius float64 }
func (c Circle) Area() float64      { return math.Pi * c.Radius * c.Radius }  // area = pi * r^2
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.Radius }         // perimeter = 2*pi*r

type Rect struct { W, H float64 }
func (r Rect) Area() float64      { return r.W * r.H }          // area = width * height
func (r Rect) Perimeter() float64 { return 2 * (r.W + r.H) }   // perimeter = 2*(w+h)

// Use the interface type as a parameter — accepts ANY type that satisfies Shape
func printInfo(s Shape) {
    fmt.Printf("Area: %.2f, Perimeter: %.2f\n", s.Area(), s.Perimeter())
}

printInfo(Circle{Radius: 5})  // Circle satisfies Shape, so this works
printInfo(Rect{W: 4, H: 6})   // Rect also satisfies Shape

// Empty interface — interface{} has no methods, so EVERY type satisfies it
func printAnything(v interface{}) {
    fmt.Println(v)  // accepts int, string, struct, anything
}
// In Go 1.18+: 'any' is an alias for interface{} (shorter to write)

// Type assertion — extract the concrete type stored inside an interface value
var i interface{} = "hello"
s, ok := i.(string)  // ok=true if i holds a string; s gets the string value

// Type switch — check what concrete type an interface value holds
func describe(i interface{}) {
    switch v := i.(type) {
    case int:
        fmt.Printf("int: %d\n", v)     // v is typed as int here
    case string:
        fmt.Printf("string: %s\n", v)  // v is typed as string here
    case bool:
        fmt.Printf("bool: %t\n", v)    // v is typed as bool here
    default:
        fmt.Printf("unknown type: %T\n", v)  // %T prints the actual type name
    }
}

// Common standard library interfaces
// io.Reader:      Read(p []byte) (n int, err error)           — anything you can read from
// io.Writer:      Write(p []byte) (n int, err error)          — anything you can write to
// fmt.Stringer:   String() string                             — custom string representation
// error:          Error() string                              — custom error type
// sort.Interface: Len() int, Less(i,j int) bool, Swap(i,j int) — custom sortable collection

// Embedding interfaces — combine two interfaces into one
type ReadWriter interface {
    io.Reader  // includes all methods from io.Reader
    io.Writer  // includes all methods from io.Writer
}
```

---

### 3.3 Goroutines

**Simple Definition:** A goroutine is a lightweight thread managed by Go's runtime, not the OS. You can run thousands of them simultaneously. Start one by putting `go` before a function call.

```go
import (
    "fmt"
    "time"
)

func printNumbers() {
    for i := 1; i <= 5; i++ {
        fmt.Println(i)
        time.Sleep(100 * time.Millisecond)  // pause 100ms between each print
    }
}

func main() {
    go printNumbers()          // 'go' keyword starts printNumbers as a concurrent goroutine
    go func() {                // anonymous function also started as a goroutine
        fmt.Println("anonymous goroutine")
    }()
    time.Sleep(1 * time.Second) // wait 1 second so goroutines have time to finish
    fmt.Println("done")
}

// Key points:
// - Goroutines are very cheap to create (~2-8 KB stack vs ~1-2 MB for OS threads)
// - The Go scheduler multiplexes many goroutines onto fewer OS threads (M:N model)
// - When main() exits, all goroutines are killed immediately
// - Use sync.WaitGroup or channels to properly coordinate goroutine completion
```

---

### 3.4 Channels

**Simple Definition:** A channel is a pipe through which goroutines can send and receive values safely. It synchronizes goroutines without needing locks.

```go
// Create channels — channels carry values of a specific type
ch := make(chan int)         // unbuffered channel: sender blocks until receiver is ready
bch := make(chan string, 5)  // buffered channel with capacity 5: sender only blocks when full

// Send a value into the channel (blocks if unbuffered and no receiver is waiting)
ch <- 42      // send the value 42 into ch
val := <-ch   // receive a value from ch (blocks until a value is available)

// Directional channel types — restrict a channel to send-only or receive-only
func produce(ch chan<- int) { ch <- 1 } // chan<- means send-only; cannot receive from it
func consume(ch <-chan int) { <-ch }    // <-chan means receive-only; cannot send into it

// Range over channel — keep receiving until the channel is closed
go func() {
    for i := 0; i < 3; i++ {
        ch <- i     // send values 0, 1, 2
    }
    close(ch)       // close() signals that no more values will be sent — range loop will end
}()
for v := range ch { // receives each value; loop exits automatically when channel is closed
    fmt.Println(v)
}

// Comma-ok idiom — check whether the channel is closed when receiving
v, ok := <-ch
if !ok { fmt.Println("channel closed") }  // ok is false when channel is closed and empty

// select — waits on multiple channel operations and runs whichever case is ready first
select {
case msg := <-ch1:
    fmt.Println("from ch1:", msg)  // received a value from ch1
case msg := <-ch2:
    fmt.Println("from ch2:", msg)  // received a value from ch2
case ch3 <- "hello":
    fmt.Println("sent to ch3")     // successfully sent "hello" into ch3
case <-time.After(1 * time.Second):
    fmt.Println("timeout")         // no channel was ready within 1 second
default:
    fmt.Println("no activity")     // default runs immediately if no other case is ready (non-blocking)
}

// Done channel pattern — use an empty struct channel to signal completion
done := make(chan struct{})  // struct{} takes zero bytes — used purely as a signal
go func() {
    defer close(done)  // closing 'done' signals to any reader that the goroutine finished
    // ... do work
}()
<-done // block here until the goroutine closes the done channel
```

---

### 3.5 sync Package — WaitGroup, Mutex, Once

**Simple Definition:**
- `WaitGroup` — waits for a group of goroutines to finish.
- `Mutex` — a lock that ensures only one goroutine accesses shared data at a time.
- `Once` — ensures a function is called only once, no matter how many goroutines call it.

```go
import "sync"

// WaitGroup — waits for a collection of goroutines to all finish
var wg sync.WaitGroup
for i := 0; i < 5; i++ {
    wg.Add(1)  // increment the counter by 1 before starting each goroutine
    go func(id int) {
        defer wg.Done()  // decrement the counter by 1 when this goroutine finishes
        fmt.Println("goroutine", id)
    }(i)
}
wg.Wait()  // block here until the counter reaches 0 (all goroutines are done)

// Mutex — ensures only one goroutine can access shared data at a time
type SafeCounter struct {
    mu    sync.Mutex  // the lock that protects 'count'
    count int         // shared counter that needs protection
}
func (c *SafeCounter) Increment() {
    c.mu.Lock()          // acquire the lock — other goroutines block here until unlock
    defer c.mu.Unlock()  // release the lock when the function returns
    c.count++            // now safe to modify count — only one goroutine can be here at a time
}

// RWMutex — allows MANY goroutines to read concurrently, but only ONE to write
var rwmu sync.RWMutex
rwmu.RLock()    // acquire a read lock — multiple readers can hold this simultaneously
rwmu.RUnlock()  // release the read lock
rwmu.Lock()     // acquire an exclusive write lock — blocks all readers and other writers
rwmu.Unlock()   // release the write lock

// Once — guarantees a function is executed exactly once, even if multiple goroutines call it
var once sync.Once
once.Do(func() {
    fmt.Println("only once")  // this block runs exactly one time no matter how many callers
})

// sync.Map — a built-in concurrent-safe map (no need for manual locking)
var sm sync.Map
sm.Store("key", "value")          // safely store a key-value pair
val, ok := sm.Load("key")         // safely retrieve a value by key; ok=false if not found
sm.Delete("key")                  // safely remove a key
sm.Range(func(k, v interface{}) bool {  // iterate over all entries safely
    fmt.Println(k, v)
    return true  // return false to stop iteration early
})
```

---

### 3.6 Generics (Go 1.18+)

**Simple Definition:** Generics let you write functions and types that work with any data type without duplicating code. You define type parameters in square brackets.

```go
// Generic function — [T, U any] declares two type parameters; 'any' means any type is allowed
func Map[T, U any](s []T, f func(T) U) []U {
    result := make([]U, len(s))  // create result slice of the output type U
    for i, v := range s {
        result[i] = f(v)  // apply function f to each element, converting T to U
    }
    return result
}

nums := []int{1, 2, 3}
doubled := Map(nums, func(n int) int { return n * 2 })  // double each element

// Type constraints — define which types are allowed as type parameters
type Number interface {
    int | int8 | int16 | int32 | int64 |  // allowed integer types
    float32 | float64                      // allowed float types
}

// Sum works with any Number type — T is constrained to numeric types only
func Sum[T Number](nums []T) T {
    var total T         // zero value for type T (0 for int, 0.0 for float64)
    for _, n := range nums {
        total += n
    }
    return total
}

fmt.Println(Sum([]int{1, 2, 3}))          // works with int slice — prints 6
fmt.Println(Sum([]float64{1.1, 2.2}))     // works with float64 slice — prints 3.3

// Generic struct — [T any] means Stack can hold elements of any type
type Stack[T any] struct {
    items []T  // internal slice that stores the stack elements
}
func (s *Stack[T]) Push(item T) { s.items = append(s.items, item) }  // add item to top
func (s *Stack[T]) Pop() (T, bool) {
    if len(s.items) == 0 {
        var zero T          // return the zero value for T if stack is empty
        return zero, false  // false signals the stack was empty
    }
    item := s.items[len(s.items)-1]      // get the top item
    s.items = s.items[:len(s.items)-1]   // remove the top item from the slice
    return item, true  // true signals a value was successfully popped
}

// golang.org/x/exp/constraints provides ready-made constraints: Ordered, Integer, Float, etc.
```

---

### 3.7 Reflection

**Simple Definition:** Reflection lets a program examine its own structure at runtime — inspect the type and value of variables, call methods dynamically, and modify values without knowing the types at compile time.

```go
import "reflect"

x := 3.14
t := reflect.TypeOf(x)   // TypeOf() returns the Type of the variable — here: float64
v := reflect.ValueOf(x)  // ValueOf() returns a Value struct wrapping the variable's value
fmt.Println(t.Kind())     // Kind() returns the underlying kind (float64, struct, slice, etc.)

// Struct field inspection using reflection
type Person struct {
    Name string `json:"name"`
    Age  int    `json:"age"`
}
p := Person{"Alice", 30}
pt := reflect.TypeOf(p)   // get the reflect.Type for Person
pv := reflect.ValueOf(p)  // get the reflect.Value for the Person instance
for i := 0; i < pt.NumField(); i++ {  // NumField() returns the number of struct fields
    field := pt.Field(i)       // Field(i) returns the StructField metadata (name, type, tag)
    value := pv.Field(i)       // Field(i) on a Value returns the value of that field
    tag   := field.Tag.Get("json")  // Tag.Get() reads the value of a specific struct tag
    fmt.Printf("Field: %s, Value: %v, Tag: %s\n", field.Name, value, tag)
}

// Modify a value through reflection — must pass a pointer to allow modification
y := 42
rv := reflect.ValueOf(&y).Elem()  // Elem() dereferences the pointer to get the actual value
rv.SetInt(100)         // SetInt() changes the underlying int value to 100
fmt.Println(y)         // prints 100 — y was changed through reflection

// Dynamically call a method by name — useful when method name is only known at runtime
method := pv.MethodByName("SomeMethod")  // look up a method by its string name
method.Call([]reflect.Value{})           // call the method with no arguments
```

---

### 3.8 Context Package

**Simple Definition:** The `context` package is used to carry deadlines, cancellation signals, and request-scoped values across API boundaries and between goroutines — used heavily in HTTP servers, databases, and gRPC.

```go
import "context"

// context.Background() — the root context; never cancelled, no deadline, no values
// context.TODO() — placeholder when you're unsure which context to use yet

// WithCancel — create a context that can be cancelled manually by calling cancel()
ctx, cancel := context.WithCancel(context.Background())
defer cancel()  // ALWAYS defer cancel() to free resources; safe to call multiple times

go func(ctx context.Context) {
    select {
    case <-ctx.Done():  // ctx.Done() channel is closed when cancel() is called
        fmt.Println("cancelled:", ctx.Err())  // ctx.Err() tells you WHY it was cancelled
    }
}(ctx)
cancel()  // manually trigger cancellation — the goroutine above will detect this

// WithTimeout — auto-cancel after a duration; no need to call cancel manually (but still should)
ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()  // still call cancel to release resources early if done before timeout
// ctx.Deadline() returns the exact Time when this context will expire

// WithDeadline — cancel at an absolute point in time
deadline := time.Now().Add(10 * time.Second)  // set deadline to 10 seconds from now
ctx, cancel = context.WithDeadline(context.Background(), deadline)
defer cancel()

// WithValue — attach request-scoped data to a context (use custom key types to avoid conflicts)
type contextKey string              // define a custom key type to prevent collision with other packages
const userKey contextKey = "user"  // define the specific key as a typed constant
ctx = context.WithValue(ctx, userKey, "alice")    // attach value "alice" under userKey
user := ctx.Value(userKey).(string)               // retrieve the value and type-assert it

// HTTP handler example — r.Context() carries the request's context automatically
func handler(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()  // get the request context — cancelled if the client disconnects
    result, err := db.QueryContext(ctx, "SELECT ...")  // query is auto-cancelled with the context
}
```

---

### 3.9 Goroutine Patterns

**Simple Definition:** Common patterns for safely coordinating goroutines to avoid race conditions, deadlocks, and resource leaks.

```go
// Pipeline pattern — chain goroutines together: each stage reads from and writes to channels

// generate() takes numbers, sends each one into a channel, then closes it
func generate(nums ...int) <-chan int {
    out := make(chan int)  // create the output channel
    go func() {
        for _, n := range nums { out <- n }  // send each number into the channel
        close(out)  // close when all numbers have been sent
    }()
    return out  // return the channel for the next stage to read from
}

// square() receives numbers from a channel, squares them, and sends results to a new channel
func square(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        for n := range in { out <- n * n }  // receive, square, and forward each value
        close(out)  // close when input channel is exhausted
    }()
    return out
}

c := generate(2, 3, 4)  // stage 1: produces 2, 3, 4
s := square(c)           // stage 2: consumes from generate, produces 4, 9, 16
for v := range s { fmt.Println(v) }  // stage 3: print each squared result

// Fan-out — one goroutine distributes work to MANY goroutines for parallel processing
// Fan-in  — MANY goroutines send results back to one goroutine for collection

// Worker pool — fixed number of goroutines process jobs from a shared queue
jobs := make(chan int, 100)     // buffered channel holds up to 100 pending jobs
results := make(chan int, 100)  // buffered channel holds up to 100 results

// Start exactly 3 worker goroutines — they all read from the same 'jobs' channel
for w := 0; w < 3; w++ {
    go func() {
        for j := range jobs {   // each worker reads jobs until the channel is closed
            results <- j * 2    // process the job and send result to results channel
        }
    }()
}

// Send 9 jobs into the jobs channel
for i := 0; i < 9; i++ { jobs <- i }
close(jobs)  // close jobs so workers know there's nothing left to process

// Collect all 9 results (we know exactly how many to expect)
for r := 0; r < 9; r++ { fmt.Println(<-results) }
```

---

---

## 4. Advanced Concepts

---

### 4.1 Memory Management & Garbage Collection

**Simple Definition:** Go automatically manages memory with a garbage collector (GC). The GC finds objects that your program can no longer reach and frees their memory. You don't call `free()` like in C.

```go
// Stack vs Heap — Go's compiler decides automatically via escape analysis
// - Local small variables that don't escape the function → Stack (fast, no GC cost)
// - Variables whose address is returned, shared with goroutines, etc. → Heap (GC managed)

// Escape analysis — run this to see which variables escape to the heap
go build -gcflags="-m" main.go

// Reducing GC pressure strategies:

// 1. sync.Pool — reuse objects instead of allocating new ones every time
var pool = sync.Pool{
    New: func() interface{} { return &bytes.Buffer{} },  // called when pool is empty
}
buf := pool.Get().(*bytes.Buffer)  // get a buffer from pool (or create new one)
buf.Reset()                        // reset it before use to clear previous data
// ... use buf
pool.Put(buf)  // return the buffer to the pool for future reuse

// 2. Preallocate slices — if you know the size upfront, avoid repeated re-allocations
s := make([]int, 0, 1000)  // length=0 but capacity=1000, no reallocation until 1000 elements

// 3. Avoid unnecessary heap allocations — prefer passing structs by value when they're small
// 4. Use value types over pointers for small structs to keep them on the stack
```

---

### 4.2 Goroutine Scheduler (GMP Model)

**Simple Definition:** Go's scheduler uses a model called GMP:
- **G** = Goroutine (Go's lightweight thread)
- **M** = Machine (OS thread)
- **P** = Processor (logical CPU, holds run queue)

Each P runs on one M and executes Goroutines from its local queue. When a goroutine blocks (e.g., system call), the M hands its P to another M. This way, Go maximizes CPU usage without using many OS threads.

```go
import "runtime"

// GOMAXPROCS sets how many OS threads can execute Go code simultaneously
runtime.GOMAXPROCS(4)  // use 4 OS threads; default is number of available CPU cores
runtime.GOMAXPROCS(0)  // passing 0 doesn't change it, just returns the current value

// Gosched() yields the processor — hints to the scheduler to run other goroutines now
runtime.Gosched()

// NumGoroutine() returns how many goroutines are currently running — useful for detecting leaks
fmt.Println(runtime.NumGoroutine())
```

---

### 4.3 Race Conditions & Race Detector

**Simple Definition:** A race condition happens when two goroutines access the same memory concurrently and at least one is writing. This causes unpredictable bugs. Go has a built-in race detector.

```go
// Detect race conditions by running your program or tests with the -race flag
go run -race main.go    // runs the program with the race detector enabled
go test -race ./...     // runs all tests with race detection

// Bad example — this HAS a data race: multiple goroutines write to 'counter' without synchronization
var counter int
for i := 0; i < 1000; i++ {
    go func() { counter++ }()  // DATA RACE: concurrent unsynchronized write
}

// Fix 1 — Mutex: lock before writing, unlock after
var mu sync.Mutex
go func() {
    mu.Lock()    // acquire the lock — only one goroutine can hold it at a time
    counter++
    mu.Unlock()  // release the lock so others can proceed
}()

// Fix 2 — atomic: hardware-level atomic operation, faster than mutex for simple increments
import "sync/atomic"
var atomicCounter int64
atomic.AddInt64(&atomicCounter, 1)          // atomically increment by 1
val := atomic.LoadInt64(&atomicCounter)     // atomically read the current value

// Fix 3 — channel: transfer ownership of the increment through a channel
ch := make(chan int)
go func() { ch <- 1 }()  // goroutine sends 1 to signal its counted increment
counter += <-ch           // main goroutine safely adds it
```

---

### 4.4 Testing

**Simple Definition:** Go has a built-in testing framework. Test files end with `_test.go`. Test functions start with `Test`, benchmark functions with `Benchmark`, and examples with `Example`.

```go
// math/add.go
package math
func Add(a, b int) int { return a + b }  // simple function we want to test

// math/add_test.go — test files MUST end in _test.go
package math
import "testing"  // import the built-in testing package

// Test functions MUST start with 'Test' and take *testing.T as the only parameter
func TestAdd(t *testing.T) {
    got := Add(2, 3)   // call the function being tested
    want := 5          // the expected result
    if got != want {
        t.Errorf("Add(2,3) = %d, want %d", got, want)  // Errorf reports a failure without stopping
    }
}

// Table-driven tests — the idiomatic Go way to test many input/output combinations
func TestAddTable(t *testing.T) {
    tests := []struct {
        name string
        a, b, want int
    }{
        {"positive", 2, 3, 5},    // test case: 2+3 should equal 5
        {"negative", -1, -2, -3}, // test case: -1+(-2) should equal -3
        {"zero", 0, 0, 0},        // test case: 0+0 should equal 0
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {  // t.Run() creates a named sub-test
            got := Add(tt.a, tt.b)
            if got != tt.want {
                t.Errorf("got %d, want %d", got, tt.want)
            }
        })
    }
}

// Benchmark functions MUST start with 'Benchmark' and take *testing.B
func BenchmarkAdd(b *testing.B) {
    for i := 0; i < b.N; i++ {  // b.N is the number of iterations set by the benchmarking tool
        Add(2, 3)
    }
}

// Run commands
go test ./...                    // run all tests in all packages
go test -v ./...                 // verbose: shows each test name and result
go test -run TestAdd             // run only tests whose name matches "TestAdd"
go test -bench .                 // run all benchmarks
go test -cover ./...             // show test coverage percentage
go test -coverprofile=coverage.out ./...  // save coverage data to a file
go tool cover -html=coverage.out          // open coverage report in browser
```

---

### 4.5 Go Modules

**Simple Definition:** Go modules are the official dependency management system. A module is a collection of Go packages defined by a `go.mod` file.

```bash
# Initialize a new module
go mod init github.com/username/myproject

# go.mod structure
module github.com/username/myproject
go 1.21
require (
    github.com/gin-gonic/gin v1.9.0
    github.com/lib/pq v1.10.7
)

# Commands
go mod tidy       # add missing / remove unused modules
go mod download   # download all dependencies
go mod vendor     # copy dependencies to vendor/
go mod verify     # check integrity of downloaded modules
go mod graph      # print dependency graph
go get github.com/some/package@v1.2.3   # add/upgrade dependency
go get github.com/some/package@latest   # get latest
```

---

### 4.6 Build Tags

**Simple Definition:** Build tags (also called build constraints) let you include or exclude files during compilation based on conditions like OS, architecture, or custom flags.

```go
//go:build linux && amd64
// +build linux,amd64  (old syntax, kept for compatibility)

package main

// File is only compiled on Linux AMD64

// Custom tag
//go:build integration

// Run: go test -tags=integration ./...

// Common built-in tags:
// linux, darwin, windows, freebsd
// amd64, arm, arm64, 386
// go1.18, go1.21
// ignore  (never compiled)
```

---

### 4.7 CGO

**Simple Definition:** CGO lets Go code call C functions and libraries. It bridges Go and C but adds complexity and disables some Go features (like cross-compilation by default).

```go
/*
#include <stdio.h>
#include <stdlib.h>

void printC(const char* msg) {
    printf("%s\n", msg);
}
*/
import "C"
import "unsafe"

func main() {
    msg := C.CString("Hello from C!")
    defer C.free(unsafe.Pointer(msg))
    C.printC(msg)
}

// CGO_ENABLED=0 disables CGO for pure Go binaries
// CGO_ENABLED=1 (default) enables it
```

---

### 4.8 Profiling

**Simple Definition:** Profiling measures where your program spends time and memory, helping you find and fix performance bottlenecks.

```go
import _ "net/http/pprof"
import "net/http"

// Add to main
go func() {
    http.ListenAndServe("localhost:6060", nil)
}()

// Then access:
// go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30
// go tool pprof http://localhost:6060/debug/pprof/heap

// CPU profile in code
import "runtime/pprof"
f, _ := os.Create("cpu.prof")
pprof.StartCPUProfile(f)
defer pprof.StopCPUProfile()

// Memory profile
f, _ = os.Create("mem.prof")
pprof.WriteHeapProfile(f)

// go tool pprof cpu.prof
// (inside pprof): top10, web, list functionName
```

---

---

## 5. Built-in Functions

Go has a small set of built-in functions that are always available without any import.

| Function | Description | Example |
|----------|-------------|---------|
| `len(v)` | Returns length of string, slice, map, array, or channel | `len("hello")` → 5 |
| `cap(v)` | Returns capacity of slice or channel | `cap(s)` |
| `make(T, args)` | Allocates and initializes slice, map, or channel | `make([]int, 5)` |
| `new(T)` | Allocates zero value of type T, returns pointer `*T` | `p := new(int)` |
| `append(s, elems...)` | Appends elements to slice | `append(s, 1, 2, 3)` |
| `copy(dst, src)` | Copies elements between slices, returns count | `copy(dst, src)` |
| `delete(m, key)` | Removes key from map | `delete(m, "key")` |
| `close(ch)` | Closes a channel | `close(ch)` |
| `panic(v)` | Stops execution, begins stack unwinding | `panic("error")` |
| `recover()` | Regains control after panic (inside defer) | `r := recover()` |
| `print(args...)` | Low-level print to stderr | `print("debug")` |
| `println(args...)` | Low-level println to stderr | `println("debug")` |
| `complex(r, i)` | Creates complex number | `complex(1, 2)` |
| `real(c)` | Returns real part of complex | `real(1+2i)` → 1 |
| `imag(c)` | Returns imaginary part of complex | `imag(1+2i)` → 2 |

---

---

## 6. Built-in Packages & Modules

---

### 6.1 `fmt` — Formatted I/O

**Use:** Printing, formatting strings, scanning input.

```go
import "fmt"

// Printing functions — three common ways to print output
fmt.Print("no newline")    // prints text with NO newline at the end
fmt.Println("with newline") // prints text and adds a newline at the end
fmt.Printf("formatted: %d, %s, %f\n", 42, "hello", 3.14)  // prints with format verbs

// Formatting verbs — used as placeholders inside format strings
// %v   — default format for any value
// %+v  — struct with field names shown
// %#v  — Go syntax representation (great for debugging)
// %T   — prints the TYPE of the value
// %d   — integer in decimal
// %f   — float (%8.2f means: total width 8, 2 decimal places)
// %s   — plain string
// %q   — quoted string with Go escape sequences
// %t   — boolean (true or false)
// %p   — pointer address in hex
// %b   — integer in binary
// %x   — integer in hex (lowercase letters)
// %X   — integer in hex (UPPERCASE letters)
// %e   — float in scientific notation
// %w   — wraps an error (only inside Errorf)

// Sprintf — formats a string and RETURNS it instead of printing it
s := fmt.Sprintf("Hello, %s! You are %d years old.", "Alice", 30)

// Errorf — creates a new formatted error; %w wraps an existing error inside it
err := fmt.Errorf("user %s: %w", username, originalErr)

// Scanning — read input from the user or a string
var name string
var age int
fmt.Scan(&name)                          // reads one whitespace-separated token
fmt.Scanln(&name, &age)                  // reads until newline
fmt.Scanf("%s %d", &name, &age)          // reads using a format pattern
fmt.Sscanf("Alice 30", "%s %d", &name, &age)  // parses from a string (not stdin)

// Stringer interface — implement String() to control how fmt prints your type
type Person struct { Name string; Age int }
func (p Person) String() string {
    return fmt.Sprintf("%s (%d)", p.Name, p.Age)  // now fmt.Println(p) uses this format
}
```

---

### 6.2 `strings` — String Operations

**Use:** Manipulating and searching strings.

```go
import "strings"

// Searching and checking
strings.Contains("seafood", "foo")           // true — checks if second string is inside the first
strings.ContainsAny("hello", "aeiou")        // true — checks if any character from second exists in first
strings.HasPrefix("Golang", "Go")            // true — checks if string starts with the given prefix
strings.HasSuffix("Golang", "lang")          // true — checks if string ends with the given suffix
strings.Count("cheese", "e")                 // 3 — counts non-overlapping occurrences of substring
strings.Index("chicken", "ken")              // 4 — returns index of first occurrence (-1 if not found)
strings.LastIndex("go gopher", "go")         // 3 — returns index of LAST occurrence

// Case conversion
strings.ToUpper("hello")    // "HELLO" — convert all characters to uppercase
strings.ToLower("HELLO")    // "hello" — convert all characters to lowercase
strings.Title("hello world") // "Hello World" — capitalize first letter of each word

// Trimming whitespace and characters
strings.TrimSpace("  hello  ")               // "hello" — remove leading and trailing whitespace
strings.Trim("###hello###", "#")             // "hello" — remove '#' from both ends
strings.TrimLeft("###hello###", "#")         // "hello###" — remove '#' only from left side
strings.TrimRight("###hello###", "#")        // "###hello" — remove '#' only from right side
strings.TrimPrefix("Mr. Smith", "Mr. ")      // "Smith" — remove prefix if it exists
strings.TrimSuffix("hello.go", ".go")        // "hello" — remove suffix if it exists

// Replacing and splitting
strings.Replace("oink oink oink", "oink", "moo", 2) // "moo moo oink" — replace first 2 occurrences
strings.ReplaceAll("oink oink", "oink", "moo")       // "moo moo" — replace ALL occurrences
strings.Split("a,b,c", ",")                           // ["a" "b" "c"] — split by separator
strings.SplitN("a,b,c", ",", 2)                       // ["a" "b,c"] — split into at most 2 parts
strings.Join([]string{"a","b","c"}, "-")               // "a-b-c" — join slice elements with separator
strings.Fields("  foo bar  baz   ")                   // ["foo" "bar" "baz"] — split by any whitespace
strings.Repeat("ab", 3)                               // "ababab" — repeat string n times

strings.EqualFold("Go", "go")  // true — case-insensitive equality check

// strings.Builder — efficiently build a string piece by piece (avoids many string allocations)
var sb strings.Builder
for i := 0; i < 3; i++ {
    sb.WriteString("hello ")  // append string to the builder buffer
}
result := sb.String()  // get the final assembled string

// strings.NewReader — wrap a string as an io.Reader for use with functions expecting a reader
r := strings.NewReader("hello")
```

---

### 6.3 `strconv` — String Conversions

**Use:** Converting between strings and other types.

```go
import "strconv"

// int <-> string (most commonly used conversions)
i, err := strconv.Atoi("42")   // Atoi = "ASCII to int" — parse string "42" into integer 42
s := strconv.Itoa(42)          // Itoa = "int to ASCII" — convert integer 42 to string "42"

// ParseXxx — parse a string into a specific Go type
b, err := strconv.ParseBool("true")                // "true"/"false"/"1"/"0" to bool
f, err := strconv.ParseFloat("3.14", 64)           // string to float64 (64 = bit precision)
i64, err := strconv.ParseInt("-42", 10, 64)        // base 10 string to int64
u64, err := strconv.ParseUint("42", 10, 64)        // base 10 string to uint64

// FormatXxx — convert a Go type into its string representation
strconv.FormatBool(true)               // "true" — bool to string
strconv.FormatFloat(3.14, 'f', 2, 64)  // "3.14" — 'f'=decimal, 2=decimal places, 64=bit size
strconv.FormatInt(-42, 16)             // "-2a" — int to hex string
strconv.FormatUint(42, 2)              // "101010" — uint to binary string

// AppendXxx — format and append to an existing byte slice (avoids creating a new string)
b := strconv.AppendInt([]byte("Age: "), 30, 10)  // appends "30" onto the byte slice
// b = "Age: 30"

// Quote / Unquote — add or remove Go-style double-quote wrapping with proper escaping
strconv.Quote("Hello, 世界")            // `"Hello, 世界"` — wraps string in quotes with escaping
strconv.Unquote(`"Hello"`)             // "Hello", nil — removes surrounding quotes
```

---

### 6.4 `math` — Mathematics

**Use:** Mathematical constants and functions.

```go
import "math"

// Rounding and absolute value
math.Abs(-5.0)         // 5.0 — returns the absolute (positive) value
math.Ceil(1.2)         // 2.0 — rounds UP to nearest integer
math.Floor(1.8)        // 1.0 — rounds DOWN to nearest integer
math.Round(1.5)        // 2.0 — rounds to nearest integer (0.5 rounds up)

// Powers and roots
math.Sqrt(16)          // 4.0 — square root of 16
math.Pow(2, 10)        // 1024.0 — 2 raised to the power of 10

// Logarithms
math.Log(math.E)       // 1.0 — natural logarithm (base e)
math.Log2(8)           // 3.0 — logarithm base 2
math.Log10(100)        // 2.0 — logarithm base 10

// Min / Max / Mod
math.Max(3.0, 5.0)     // 5.0 — returns the larger of two values
math.Min(3.0, 5.0)     // 3.0 — returns the smaller of two values
math.Mod(10, 3)        // 1.0 — floating-point remainder of 10/3

// Trigonometry
math.Sin(math.Pi/2)    // 1.0 — sine of 90 degrees (pi/2 radians)
math.Cos(0)            // 1.0 — cosine of 0 radians

// Special values
math.Inf(1)            // +Infinity — positive infinity
math.IsNaN(math.NaN()) // true — checks if value is NaN (Not a Number)
math.IsInf(math.Inf(1), 1) // true — checks if value is positive infinity

// Useful constants
math.Pi         // 3.14159... — pi
math.E          // 2.71828... — Euler's number
math.MaxInt64   // largest possible int64 value
math.MaxFloat64 // largest possible float64 value
math.SmallestNonzeroFloat64  // smallest positive non-zero float64

import "math/rand"
rand.Intn(100)            // random int in range [0, 100) — not including 100
rand.Float64()            // random float64 in range [0.0, 1.0)
rand.Seed(time.Now().UnixNano())  // seed with current time for different results each run (pre-go1.20)
// Go 1.20+: rand is automatically seeded, no need to call Seed
rng := rand.New(rand.NewSource(42))  // deterministic RNG — same seed always gives same sequence
```

---

### 6.5 `os` — Operating System Interface

**Use:** File operations, environment variables, processes, exit codes.

```go
import "os"

// Opening and creating files
f, err := os.Open("file.txt")             // open file for reading only
f, err = os.Create("new.txt")             // create a new file (or truncate existing) for writing
f, err = os.OpenFile("file.txt", os.O_APPEND|os.O_WRONLY, 0644)  // open with specific flags and permissions
defer f.Close()  // always close the file when done — defer ensures it's called even on error

// Reading and writing file data
f.Write([]byte("hello"))    // write raw bytes to the file
f.WriteString("world")      // write a string directly to the file
buf := make([]byte, 1024)   // create a buffer to hold read data
n, err := f.Read(buf)       // read up to 1024 bytes; n = actual bytes read

// File metadata
info, err := os.Stat("file.txt")  // get metadata about a file without opening it
info.Name()     // returns just the filename (no path)
info.Size()     // returns file size in bytes
info.IsDir()    // returns true if this is a directory
info.Mode()     // returns file permission bits (e.g., 0755)
info.ModTime()  // returns last modification time as time.Time

// File and directory management
os.Remove("file.txt")              // delete a single file
os.Rename("old.txt", "new.txt")    // rename or move a file
os.MkdirAll("a/b/c", 0755)         // create nested directories; 0755 = standard permissions
os.RemoveAll("a")                  // delete a directory and all its contents recursively

// Environment variables
os.Getenv("HOME")           // get the value of an environment variable
os.Setenv("KEY", "value")   // set an environment variable for the current process
os.Unsetenv("KEY")          // remove an environment variable
os.Environ()                // get all environment variables as a []string slice

// Process control
os.Args         // slice of command-line arguments; os.Args[0] is the program name
os.Getpid()     // returns the current process ID
os.Exit(1)      // terminate immediately with exit code (deferred functions do NOT run)

// Standard I/O streams
os.Stdin, os.Stdout, os.Stderr  // standard input, output, and error streams
```

---

### 6.6 `io` and `io/ioutil` — I/O Utilities

**Use:** Reading, writing, copying streams of data.

```go
import "io"

// Copying data between streams
io.Copy(dst, src)               // copy all bytes from src Reader to dst Writer; returns bytes copied
io.CopyN(dst, src, 1024)        // copy exactly n bytes from src to dst
io.ReadAll(r)                   // read everything from a Reader into a byte slice
io.WriteString(w, "hello")      // write a string to any Writer (no []byte conversion needed)
io.Discard                      // a Writer that throws away all data written to it (/dev/null)
io.LimitReader(r, 1024)         // wrap a Reader to only allow reading up to n bytes

// Pipe — connects a writer to a reader in memory; great for passing data between goroutines
pr, pw := io.Pipe()       // pr = reader end, pw = writer end
go func() {
    pw.Write([]byte("data"))  // goroutine writes data into the pipe
    pw.Close()                // close the write end to signal end-of-data to the reader
}()
data, _ := io.ReadAll(pr)  // read all data that was written to the pipe

// Multi reader/writer — combine multiple streams
mr := io.MultiReader(r1, r2, r3)  // read from r1 first, then r2, then r3 sequentially
mw := io.MultiWriter(w1, w2)      // write to ALL writers simultaneously (like tee)

// TeeReader — reads from r and ALSO writes every byte to w (like a tap on a pipe)
tr := io.TeeReader(r, w)

import "bufio"
// bufio.NewReader — wraps a Reader with a buffer for efficient reading
br := bufio.NewReader(file)
line, err := br.ReadString('\n')  // read up to and including the newline character

// Scanner — easy line-by-line reading with automatic buffer management
scanner := bufio.NewScanner(file)
for scanner.Scan() {              // Scan() advances to the next line; returns false when done
    fmt.Println(scanner.Text())   // Text() returns the current line as a string
}

// bufio.NewWriter — wraps a Writer with a buffer for efficient batch writing
bw := bufio.NewWriter(file)
bw.WriteString("buffered")  // write to the internal buffer (not to file yet)
bw.Flush()                  // MUST call Flush() to actually write buffered data to the file
```

---

### 6.7 `encoding/json` — JSON

**Use:** Encoding Go values to JSON and decoding JSON to Go values.

```go
import "encoding/json"

// Struct tags control how fields are named and handled in JSON
type User struct {
    ID       int    `json:"id"`              // JSON key will be "id" (lowercase)
    Name     string `json:"name"`            // JSON key will be "name"
    Password string `json:"-"`              // "-" means this field is NEVER included in JSON
    Email    string `json:"email,omitempty"` // omitempty: skip this field if it is empty/zero
}

// Marshal — convert a Go value TO JSON bytes
u := User{ID: 1, Name: "Alice", Email: ""}
data, err := json.Marshal(u)
// result: {"id":1,"name":"Alice"}  (email omitted because omitempty)

// MarshalIndent — same as Marshal but produces human-readable indented JSON
data, err = json.MarshalIndent(u, "", "  ")  // prefix="", indent=2 spaces

// Unmarshal — convert JSON bytes INTO a Go value (must pass pointer to target)
var u2 User
err = json.Unmarshal([]byte(`{"id":2,"name":"Bob"}`), &u2)  // &u2 fills u2 with the data

// Encoder/Decoder — streaming JSON for HTTP bodies or large files (more efficient)
enc := json.NewEncoder(os.Stdout)  // write JSON directly to any Writer
enc.Encode(u)                      // encodes u and writes to stdout with a newline

dec := json.NewDecoder(r.Body)     // read JSON from any Reader (e.g., HTTP request body)
dec.Decode(&u2)                    // decode next JSON value from the reader into u2

// Unknown JSON structure — decode into a map when you don't know the structure ahead of time
var m map[string]interface{}
json.Unmarshal(data, &m)  // each JSON field becomes a map entry

// json.RawMessage — delay parsing of a JSON field until you know what type to expect
type Envelope struct {
    Type    string          `json:"type"`
    Payload json.RawMessage `json:"payload"`  // kept as raw bytes; decode later based on Type
}
```

---

### 6.8 `net/http` — HTTP Client & Server

**Use:** Building HTTP servers and making HTTP client requests.

```go
import "net/http"

// --- SERVER ---
// HandleFunc registers a handler function for a URL path pattern
http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(w, "Hello, %s!", r.URL.Path[1:])  // write the response body
})
http.ListenAndServe(":8080", nil)  // start the HTTP server on port 8080; nil uses default mux

// Custom handler — any type with ServeHTTP method satisfies http.Handler
type MyHandler struct{}
func (h MyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")  // set response header before writing body
    w.WriteHeader(http.StatusOK)                         // set the HTTP status code (200)
    json.NewEncoder(w).Encode(map[string]string{"status": "ok"})  // write JSON body
}

// ServeMux — a custom HTTP router that maps URL patterns to handlers
mux := http.NewServeMux()
mux.HandleFunc("/users", usersHandler)  // register handler function for /users path
mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("."))))  // serve static files

// http.Server with timeouts — always set timeouts in production to prevent resource leaks
server := &http.Server{
    Addr:         ":8080",
    Handler:      mux,
    ReadTimeout:  10 * time.Second,  // max time to read the full request including body
    WriteTimeout: 10 * time.Second,  // max time to write the response
    IdleTimeout:  60 * time.Second,  // max time between requests for keep-alive connections
}
server.ListenAndServe()

// Request fields — accessing data from an incoming HTTP request
r.Method             // HTTP method: "GET", "POST", "PUT", "DELETE", etc.
r.URL.Path           // URL path: e.g. "/users/123"
r.URL.Query()        // query parameters as map[string][]string: e.g. ?name=alice
r.Header.Get("Authorization")  // read a specific request header value
r.Body               // the request body as an io.ReadCloser
json.NewDecoder(r.Body).Decode(&payload)  // decode JSON request body into a Go struct

// Response writer methods — build and send the HTTP response
w.Header().Set("Content-Type", "application/json")  // set response header
w.WriteHeader(http.StatusCreated)                    // send HTTP 201 status code
w.Write([]byte("created"))                           // write response body bytes
http.Error(w, "Not Found", http.StatusNotFound)      // send error response with status 404
http.Redirect(w, r, "/new-url", http.StatusMovedPermanently)  // redirect client to new URL

// --- CLIENT ---
// Simple GET request
resp, err := http.Get("https://api.example.com/users")
defer resp.Body.Close()           // always close response body to avoid connection leaks
body, _ := io.ReadAll(resp.Body)  // read the entire response body

// POST request — send JSON data to a server
payload := User{Name: "Alice"}
data, _ := json.Marshal(payload)                                            // encode to JSON
resp, err = http.Post(url, "application/json", bytes.NewBuffer(data))  // send POST with JSON body

// Custom client with timeout and context — recommended for production use
client := &http.Client{Timeout: 10 * time.Second}  // client-wide timeout
req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)  // request with cancellation support
req.Header.Set("Authorization", "Bearer token")              // set auth header on request
resp, err = client.Do(req)                                   // send the request
```

---

### 6.9 `database/sql` — SQL Database

**Use:** Generic interface to SQL databases. Requires a driver (e.g., `lib/pq` for PostgreSQL, `go-sql-driver/mysql` for MySQL).

```go
import (
    "database/sql"
    _ "github.com/lib/pq"  // blank import registers the PostgreSQL driver as a side-effect
)

// Open a connection to the database (doesn't actually connect until first use)
db, err := sql.Open("postgres", "user=postgres dbname=mydb sslmode=disable")
if err != nil { log.Fatal(err) }  // sql.Open rarely fails; actual connection errors appear on first use
defer db.Close()  // close all database connections when the program exits
db.Ping()         // Ping() verifies the connection to the database actually works

// Query multiple rows — returns a *Rows cursor to iterate over results
rows, err := db.Query("SELECT id, name FROM users WHERE age > $1", 18)  // $1 is a placeholder
defer rows.Close()  // always close rows to release the database connection
for rows.Next() {   // Next() advances to the next row; returns false when no more rows
    var id int
    var name string
    rows.Scan(&id, &name)  // Scan reads the current row's columns into variables
}
rows.Err()  // always check for errors that occurred during iteration

// QueryRow — query exactly one row (more efficient than Query for single results)
var name string
err = db.QueryRow("SELECT name FROM users WHERE id=$1", 1).Scan(&name)
if err == sql.ErrNoRows { /* no matching row found */ }  // sql.ErrNoRows is the sentinel for empty result

// Exec — for INSERT, UPDATE, DELETE — returns number of rows affected
result, err := db.Exec("INSERT INTO users(name, age) VALUES($1, $2)", "Alice", 30)
result.LastInsertId()  // get the auto-generated ID (MySQL/SQLite; not all databases support this)
result.RowsAffected()  // number of rows changed by the statement

// Transactions — group multiple statements so they all succeed or all fail
tx, err := db.Begin()  // start a new transaction
_, err = tx.Exec("UPDATE accounts SET balance=balance-$1 WHERE id=$2", 100, 1)  // debit
_, err = tx.Exec("UPDATE accounts SET balance=balance+$1 WHERE id=$2", 100, 2)  // credit
if err != nil {
    tx.Rollback()  // undo all changes in the transaction on error
} else {
    tx.Commit()    // permanently apply all changes in the transaction
}

// Prepared statements — compile a query once, execute many times with different parameters
stmt, err := db.Prepare("SELECT name FROM users WHERE id=$1")
defer stmt.Close()              // close the statement when no longer needed
stmt.QueryRow(1).Scan(&name)    // execute with parameter 1

// Connection pool settings — tune for your application's load
db.SetMaxOpenConns(25)                  // max total connections to keep open
db.SetMaxIdleConns(25)                  // max idle connections in the pool
db.SetConnMaxLifetime(5 * time.Minute)  // recycle connections older than 5 minutes
```

---

### 6.10 `time` — Time and Duration

**Use:** Parsing, formatting, comparing times, sleeping, and working with durations.

```go
import "time"

// Get current date and time
now := time.Now()                   // returns current local time as a time.Time value
fmt.Println(now.Year(), now.Month(), now.Day())      // extract date components
fmt.Println(now.Hour(), now.Minute(), now.Second())  // extract time components
fmt.Println(now.Weekday())    // returns day of the week: Monday, Tuesday, etc.
fmt.Println(now.Unix())       // Unix timestamp: seconds elapsed since Jan 1, 1970
fmt.Println(now.UnixMilli())  // Unix timestamp in milliseconds
fmt.Println(now.UnixNano())   // Unix timestamp in nanoseconds (highest precision)

// Create a specific point in time
t := time.Date(2024, time.January, 15, 10, 30, 0, 0, time.UTC)  // year, month, day, hour, min, sec, ns, timezone

// Duration constants — use these to build readable time durations
time.Nanosecond   // 1 nanosecond
time.Microsecond  // 1000 nanoseconds
time.Millisecond  // 1,000,000 nanoseconds
time.Second       // 1,000,000,000 nanoseconds
time.Minute       // 60 seconds
time.Hour         // 60 minutes

// Pause execution for a given duration
time.Sleep(2 * time.Second)         // pause for 2 seconds
time.Sleep(500 * time.Millisecond)  // pause for 500 milliseconds

// Duration arithmetic
elapsed := time.Since(start)    // how much time has passed since 'start'
remaining := time.Until(end)    // how much time remains until 'end'
d := time.Duration(5) * time.Hour + 30*time.Minute  // create a custom duration

// Comparing times
t1.Before(t2)   // true if t1 is earlier than t2
t1.After(t2)    // true if t1 is later than t2
t1.Equal(t2)    // true if t1 and t2 represent the same instant
t2.Sub(t1)      // returns the Duration between t1 and t2

// Adding time
tomorrow := now.Add(24 * time.Hour)   // add 24 hours to get tomorrow
nextMonth := now.AddDate(0, 1, 0)     // add 0 years, 1 month, 0 days

// Formatting — IMPORTANT: Go uses a fixed reference time: Mon Jan 2 15:04:05 MST 2006
now.Format("2006-01-02 15:04:05")  // format as "YYYY-MM-DD HH:MM:SS"
now.Format(time.RFC3339)            // standard format: "2024-01-15T10:30:00Z"
now.Format(time.RFC1123)            // HTTP date format

// Parsing a string into a time.Time
t, err := time.Parse("2006-01-02", "2024-01-15")  // parse using the same reference time layout
t, err = time.ParseInLocation("2006-01-02 15:04:05", "2024-01-15 10:30:00", time.Local)

// Timer — fires once after the duration
timer := time.NewTimer(5 * time.Second)
<-timer.C        // block until the timer fires; timer.C is a channel
timer.Stop()     // cancel the timer if it hasn't fired yet

// Ticker — fires repeatedly at fixed intervals
ticker := time.NewTicker(1 * time.Second)
defer ticker.Stop()  // always stop ticker when done to avoid goroutine leaks
for tick := range ticker.C {
    fmt.Println("tick at", tick)  // runs once every second
}

// AfterFunc — execute a function in a new goroutine after the duration
time.AfterFunc(1*time.Second, func() { fmt.Println("done") })
```

---

### 6.11 `sort` — Sorting

**Use:** Sorting slices and user-defined collections.

```go
import "sort"

// Sort slices of built-in types in ascending order
ints := []int{5, 2, 4, 1, 3}
sort.Ints(ints)     // sorts the slice in-place: [1 2 3 4 5]

strs := []string{"banana", "apple", "cherry"}
sort.Strings(strs)  // sorts alphabetically in-place: [apple banana cherry]

floats := []float64{3.14, 1.41, 2.71}
sort.Float64s(floats)  // sorts floats in-place

// Binary search — find where a value is (or would be) in a SORTED slice
idx := sort.SearchInts(ints, 3)   // returns index where 3 is (or would be inserted to keep order)

// Custom sort using sort.Slice — provide a less() function that defines the sort order
people := []struct{ Name string; Age int }{
    {"Alice", 30}, {"Bob", 25}, {"Carol", 35},
}
sort.Slice(people, func(i, j int) bool {
    return people[i].Age < people[j].Age  // sort by Age ascending
})

// SliceStable — same as Slice but preserves the original order of equal elements
sort.SliceStable(people, func(i, j int) bool {
    return people[i].Name < people[j].Name  // sort alphabetically by Name
})

// Check if a slice is already sorted
sort.IntsAreSorted(ints)  // returns true if ints is already in ascending order

// sort.Interface — implement 3 methods to make any custom type sortable
type ByLength []string
func (s ByLength) Len() int           { return len(s) }                // number of elements
func (s ByLength) Less(i, j int) bool { return len(s[i]) < len(s[j]) } // compare elements
func (s ByLength) Swap(i, j int)      { s[i], s[j] = s[j], s[i] }    // exchange two elements
sort.Sort(ByLength(strs))  // sort strings by their length
```

---

### 6.12 `errors` — Error Handling

**Use:** Creating and inspecting errors.

```go
import "errors"

// Create a simple error with a fixed message
err := errors.New("not found")

// Wrap an error with additional context (Go 1.13+)
wrapped := fmt.Errorf("processing: %w", err)   // %w wraps 'err' inside the new error
unwrapped := errors.Unwrap(wrapped)              // Unwrap() extracts the original inner error

// errors.Is() — checks if the target error appears ANYWHERE in the error chain
errors.Is(wrapped, err)     // true — even though wrapped is different, err is inside it

// errors.As() — checks if any error in the chain matches a specific type, and extracts it
var nfe *NotFoundError
if errors.As(err, &nfe) {
    fmt.Println(nfe.Resource)  // nfe now holds the typed error with extra fields
}

// Sentinel errors — predefined package-level error values for common error conditions
var (
    ErrNotFound     = errors.New("not found")      // returned when a requested item doesn't exist
    ErrUnauthorized = errors.New("unauthorized")   // returned when auth fails
    ErrForbidden    = errors.New("forbidden")      // returned when user lacks permission
)
```

---

### 6.13 `sync/atomic` — Atomic Operations

**Use:** Lock-free, thread-safe operations on primitive types. Faster than mutexes for simple counters/flags.

```go
import "sync/atomic"

var counter int64  // the shared counter value

// AddInt64 — atomically add a value and return the new total (thread-safe, no mutex needed)
new := atomic.AddInt64(&counter, 1)  // increment by 1, returns the updated value

// Load and Store — atomically read or write a value
val := atomic.LoadInt64(&counter)      // read the current value safely without a lock
atomic.StoreInt64(&counter, 42)        // set the value to 42 safely without a lock

// Compare and Swap (CAS) — only update if the current value matches the expected value
swapped := atomic.CompareAndSwapInt64(&counter, 42, 100)
// swapped=true if counter was 42 and is now set to 100; false if counter wasn't 42

// Swap — set a new value and return the old value in one atomic operation
old := atomic.SwapInt64(&counter, 0)  // set counter to 0, returns the old value

// atomic.Value — store/load any type atomically (useful for config hot-reload)
var v atomic.Value
v.Store(map[string]int{"key": 1})      // store any value atomically
m := v.Load().(map[string]int)         // load and type-assert back to the original type
```

---

### 6.14 `log` — Logging

**Use:** Basic logging with timestamps. The standard logger writes to stderr.

```go
import "log"

// Basic logging — automatically prefixes each message with the date and time
log.Print("log message")          // print without newline
log.Println("with newline")       // print with newline (same as Print + \n)
log.Printf("formatted: %d", 42)   // print with format verbs
log.Fatal("error")                // log the message and then call os.Exit(1) to stop the program
log.Fatalf(...)                   // same as Fatal but with format verbs
log.Panic("panic")                // log the message and then call panic()

// Customize the default logger
log.SetPrefix("[APP] ")  // add a prefix to every log line
log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)  // show date, time, and source file:line
// Available flags: Ldate, Ltime, Lmicroseconds, Llongfile, Lshortfile, LUTC, Lmsgprefix

// Create your own logger with a custom destination and prefix
logger := log.New(os.Stdout, "INFO: ", log.Ldate|log.Ltime)  // writes to stdout with "INFO: " prefix
logger.Println("custom logger")

// Redirect log output to a file
f, _ := os.OpenFile("app.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
log.SetOutput(f)  // all subsequent log calls will write to this file
```

---

### 6.15 `regexp` — Regular Expressions

**Use:** Pattern matching and text manipulation with regular expressions.

```go
import "regexp"

// Compile a regular expression pattern into a reusable Regexp object
re := regexp.MustCompile(`\d+`)     // MustCompile panics on invalid pattern (use in package init)
re2, err := regexp.Compile(`\d+`)   // Compile returns error on invalid pattern (safer)

// Test if a string matches the pattern
re.MatchString("abc123")            // true — "abc123" contains one or more digits
regexp.MatchString(`\d+`, "abc123") // one-liner match test (returns bool, error)

// Find the first match
re.FindString("abc123def456")         // "123" — returns first match
re.FindAllString("abc123def456", -1)  // ["123" "456"] — -1 means find ALL matches
re.FindStringIndex("abc123", -1)      // [3 6] — start and end index of first match

// Find with capture groups — parentheses () create groups
re3 := regexp.MustCompile(`(\w+)@(\w+)\.(\w+)`)  // pattern with 3 capture groups for email
match := re3.FindStringSubmatch("user@example.com")
// match[0]="user@example.com" (full match), match[1]="user", match[2]="example", match[3]="com"

// Replace matches
re.ReplaceAllString("abc123def456", "NUM")       // "abcNUMdefNUM" — replace all matches with "NUM"
re.ReplaceAllLiteralString("a.b.c", ".", "-")    // treat replacement as literal (no back-references)
re.ReplaceAllStringFunc("abc123", strings.ToUpper) // apply a function to each match

// Split string by the pattern
re.Split("a1b2c3", -1)   // ["a" "b" "c" ""] — splits on digit matches
```

---

### 6.16 `path/filepath` — File Path Manipulation

**Use:** OS-aware file path operations.

```go
import "path/filepath"

// Join — build a path from parts using OS-correct separator (/ on Linux/Mac, \ on Windows)
filepath.Join("usr", "local", "bin")   // "usr/local/bin"
filepath.Abs("relative/path")          // converts relative path to absolute path from cwd
filepath.Dir("/usr/local/bin/go")      // "/usr/local/bin" — directory component (all except last)
filepath.Base("/usr/local/bin/go")     // "go" — last element of the path (filename)
filepath.Ext("file.tar.gz")            // ".gz" — file extension (from last dot)
filepath.Split("/usr/local/bin/go")    // "/usr/local/bin/", "go" — splits into dir and file
filepath.Clean("usr//local/./bin")     // "usr/local/bin" — remove extra slashes and . references

// Walk — recursively visit every file and directory starting from a root path
filepath.Walk(".", func(path string, info os.FileInfo, err error) error {
    if err != nil { return err }         // handle errors accessing this path
    fmt.Println(path, info.IsDir())      // print path and whether it's a directory
    return nil                           // return nil to continue walking
})

// Glob — find all files matching a pattern
matches, _ := filepath.Glob("*.go")    // returns all .go files in the current directory
```

---

### 6.17 `bufio` — Buffered I/O

**Use:** Efficient line-by-line reading from files or stdin.

```go
import "bufio"

// Scanner — the easiest way to read input line by line
scanner := bufio.NewScanner(os.Stdin)  // wrap stdin with a scanner
for scanner.Scan() {                   // Scan() reads the next line; returns false at EOF
    line := scanner.Text()             // Text() returns the current line as a string
    fmt.Println(line)
}
if err := scanner.Err(); err != nil {
    log.Fatal(err)  // check for scanner errors AFTER the loop (not inside)
}

// Increase scanner buffer size for reading very long lines (default is 64KB)
scanner.Buffer(make([]byte, 1024*1024), 1024*1024)  // buffer up to 1MB lines

// Scanner split functions — control how the scanner divides the input stream
scanner.Split(bufio.ScanWords)   // split by whitespace into words (default is ScanLines)
scanner.Split(bufio.ScanBytes)   // split into individual bytes
scanner.Split(bufio.ScanRunes)   // split into individual Unicode characters

// Buffered reader — lower-level reading with more control
br := bufio.NewReader(file)
line, err := br.ReadString('\n')  // read until the given delimiter character
char, _, err := br.ReadRune()     // read one Unicode character

// Buffered writer — collect writes in memory before flushing to disk (more efficient)
bw := bufio.NewWriter(os.Stdout)
bw.WriteString("buffered output")  // writes to internal buffer (NOT to stdout yet)
bw.Flush()                         // MUST call Flush() to actually send buffer to stdout
```

---

### 6.18 `crypto` — Cryptography

**Use:** Hashing, encryption, and secure random numbers.

```go
import (
    "crypto/sha256"  // SHA-256 hashing algorithm
    "crypto/sha512"  // SHA-512 hashing algorithm
    "crypto/md5"     // MD5 hashing (not recommended for security)
    "crypto/hmac"    // HMAC message authentication
    "crypto/aes"     // AES encryption/decryption
    "crypto/rand"    // cryptographically secure random number generator
    "crypto/tls"     // TLS/SSL configuration
)

// SHA-256 hash — create a fingerprint of data (one-way, cannot be reversed)
h := sha256.New()            // create a new hash object
h.Write([]byte("hello world"))  // feed data into the hasher
hash := h.Sum(nil)           // Sum() finalizes and returns the hash bytes (nil appends to nothing)
fmt.Printf("%x\n", hash)     // %x prints bytes as hex string

// One-liner version if you only need to hash once
hash2 := sha256.Sum256([]byte("hello world"))  // returns [32]byte array directly

// HMAC — message authentication code (proves a message came from someone with the secret key)
key := []byte("secret")
mac := hmac.New(sha256.New, key)     // create HMAC using SHA-256 as the hash function
mac.Write([]byte("message"))         // feed the message
signature := mac.Sum(nil)            // get the HMAC bytes
valid := hmac.Equal(signature, expectedMAC)  // compare signatures in constant time (prevents timing attacks)

// Secure random — use crypto/rand (NOT math/rand) for security-sensitive random data
token := make([]byte, 32)   // 32 bytes = 256 bits of randomness
rand.Read(token)            // fills token with cryptographically secure random bytes
fmt.Printf("%x\n", token)  // print as 64-character hex string

// bcrypt — the correct way to hash passwords (slow by design to resist brute-force attacks)
import "golang.org/x/crypto/bcrypt"
hashed, _ := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)  // hash the password
err := bcrypt.CompareHashAndPassword(hashed, []byte("password"))  // verify; err==nil means match
```

---

### 6.19 `encoding/base64` — Base64

**Use:** Encoding binary data as ASCII text (e.g., for HTTP headers, JWTs).

```go
import "encoding/base64"

// Standard encoding — encodes binary data as printable ASCII text
encoded := base64.StdEncoding.EncodeToString([]byte("hello world"))  // encode bytes to base64 string
decoded, err := base64.StdEncoding.DecodeString(encoded)             // decode base64 string back to bytes

// URL-safe encoding — uses '-' and '_' instead of '+' and '/' (safe for URLs and file names)
encoded = base64.URLEncoding.EncodeToString([]byte("hello world"))

// Raw encoding — no padding '=' characters at the end (used in JWTs and some protocols)
encoded = base64.RawStdEncoding.EncodeToString([]byte("hello"))
```

---

### 6.20 `flag` — Command-Line Flags

**Use:** Parsing command-line arguments.

```go
import "flag"

// Define flags — each returns a pointer to the flag's value
name    := flag.String("name", "World", "a name to say hello to")      // string flag
age     := flag.Int("age", 0, "age of person")                         // integer flag
verbose := flag.Bool("verbose", false, "enable verbose mode")           // boolean flag
timeout := flag.Duration("timeout", 30*time.Second, "request timeout") // duration flag
// Arguments: flag name, default value, description (shown by --help)

flag.Parse()  // MUST call Parse() to actually read the command-line arguments

remaining := flag.Args()  // returns any non-flag arguments after all flags have been parsed
fmt.Printf("Hello, %s!\n", *name)   // dereference the pointer to get the actual value
if *verbose { log.SetFlags(log.Lshortfile) }  // use *verbose to get the bool value

// Usage: ./app -name Alice -age 30 -verbose
// Usage: ./app --help   (auto-generated help message)
```

---

### 6.21 `os/exec` — Running External Commands

**Use:** Executing shell commands and other programs.

```go
import "os/exec"

// Simple command — run a command and capture its output
out, err := exec.Command("ls", "-la").Output()  // Output() runs the command and returns stdout
fmt.Println(string(out))  // convert bytes to string for printing

// CombinedOutput — capture both stdout AND stderr together
out, err = exec.Command("go", "build", ".").CombinedOutput()

// Streaming output — connect command output directly to parent process streams
cmd := exec.Command("ping", "google.com")
cmd.Stdout = os.Stdout  // forward command's stdout to this process's stdout
cmd.Stderr = os.Stderr  // forward command's stderr to this process's stderr
cmd.Start()             // Start() launches the command without waiting for it to finish
cmd.Wait()              // Wait() blocks until the command completes; collect its exit status
// cmd.Run() is a shortcut for Start() + Wait() combined

// CommandContext — attach a context to auto-cancel the command on timeout or cancellation
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
cmd = exec.CommandContext(ctx, "sleep", "10")  // this command will be killed after 5 seconds
cmd.Run()  // returns an error because the context cancelled it before it finished
```

---

### 6.22 Other Notable Packages

| Package | Purpose |
|---------|---------|
| `bytes` | Manipulation of byte slices (similar to strings package) |
| `unicode` | Unicode character classification |
| `math/big` | Arbitrary-precision integers and floats |
| `compress/gzip` | Gzip compression/decompression |
| `archive/zip`, `archive/tar` | ZIP/TAR archive creation and reading |
| `html/template` | HTML templating with auto-escaping (XSS safe) |
| `text/template` | General text templating |
| `net` | Low-level network I/O (TCP, UDP) |
| `net/url` | URL parsing and construction |
| `sync/errgroup` | Group of goroutines with error propagation |
| `testing/iotest` | I/O testing utilities |
| `runtime` | Go runtime information and control |
| `runtime/debug` | Stack traces and GC tuning |
| `plugin` | Loading Go plugins at runtime |
| `unsafe` | Low-level unsafe operations (use with extreme caution) |
| `reflect` | Runtime reflection |
| `embed` | Embed files into Go binary |

---

---

## 7. Interview Questions — Basic

---

**Q1. What is Go? Why was it created?**

**Answer:** Go is a statically typed, compiled, open-source language created at Google in 2007 (public release 2009) by Robert Griesemer, Rob Pike, and Ken Thompson. It was created to solve problems with slow build times in C++ and Java at Google, while also making it easier to write concurrent programs and maintain large codebases. In simple words: Google needed a fast, simple language for big systems that's easy to work with.

---

**Q2. What are the main features of Go?**

**Answer:** The key features are: (1) **Simplicity** — minimal syntax, no classes, no inheritance; (2) **Fast compilation** — builds in seconds; (3) **Goroutines & channels** — built-in concurrency; (4) **Garbage collection** — automatic memory management; (5) **Static typing** — type safety at compile time; (6) **Cross-platform compilation** — build for any OS from any OS; (7) **No runtime dependencies** — statically compiled single binary.

---

**Q3. What is the difference between `var x int` and `x := 0`?**

**Answer:** Both declare an integer variable, but `:=` (short variable declaration) is only allowed inside functions and requires the type to be inferred. `var` can be used both inside and outside functions and can declare without initialization. Also, `:=` requires at least one new variable on the left side.

---

**Q4. What are zero values in Go?**

**Answer:** When you declare a variable without assigning it a value, Go automatically gives it a "zero value" — the default empty state for that type. `int` → 0, `float64` → 0.0, `bool` → false, `string` → "", pointers/slices/maps/channels/interfaces → nil. This prevents "use before initialization" bugs.

---

**Q5. What is the difference between an array and a slice in Go?**

**Answer:** An **array** has a fixed size that is part of its type — `[5]int` and `[6]int` are different types. A **slice** is a flexible view into an array — it has a length and capacity and can grow. Arrays are value types (copied when assigned), slices are reference types (share the underlying array). In practice, slices are used almost everywhere.

---

**Q6. How does `make` differ from `new`?**

**Answer:** `new(T)` allocates memory for type T filled with zeros and returns a `*T` (pointer). It works for any type. `make(T, ...)` is only for slices, maps, and channels — it initializes the internal data structure and returns T (not a pointer). In simple words: use `new` for a pointer to a zero value, use `make` to create a ready-to-use slice/map/channel.

---

**Q7. What is a goroutine? How is it different from a thread?**

**Answer:** A goroutine is a lightweight function that runs concurrently, managed by Go's runtime. Unlike OS threads, goroutines start with a very small stack (~2–8 KB vs ~1–2 MB for threads), are multiplexed onto OS threads by the Go scheduler, and can number in the thousands or millions. Starting a goroutine with `go func()` is much cheaper than creating a thread.

---

**Q8. What is a channel in Go?**

**Answer:** A channel is a typed conduit through which goroutines can communicate by sending and receiving values. It provides safe data sharing without explicit locks. Unbuffered channels synchronize sender and receiver (both must be ready). Buffered channels can hold a limited number of values before blocking the sender.

---

**Q9. What is `defer` in Go?**

**Answer:** `defer` schedules a function call to execute just before the surrounding function returns, no matter how it returns (normal return, panic, or any return path). Multiple deferred calls run in LIFO order. It's mainly used for cleanup — closing files, releasing locks, logging, and recovering from panics.

---

**Q10. How does Go handle errors?**

**Answer:** Go doesn't use exceptions. Instead, functions return an `error` value as the last return value. The caller explicitly checks if `err != nil` and handles it. This makes error handling deliberate and visible. You create errors with `errors.New()` or `fmt.Errorf()`, and can wrap/unwrap errors using `%w` and `errors.Is()/errors.As()`.

---

**Q11. What is the difference between a pointer receiver and a value receiver?**

**Answer:** A **value receiver** gets a copy of the struct — changes inside the method don't affect the original. A **pointer receiver** gets a reference — changes modify the original. Use pointer receivers when: you need to modify the struct, the struct is large (avoid copying), or you want consistency across methods.

---

**Q12. What is an interface in Go? How is it different from interfaces in Java/C#?**

**Answer:** An interface in Go defines a set of method signatures. Any type that has those methods automatically satisfies the interface — without explicitly declaring "implements." This is called **implicit/structural typing** or **duck typing**. In Java/C#, you must explicitly say `implements SomeInterface`. Go's approach is more flexible and decoupled.

---

**Q13. What is the blank identifier `_`?**

**Answer:** `_` is the blank identifier. You use it to discard values you don't need — like ignoring one return value, ignoring a loop index, or importing a package for side effects only (`import _ "pkg"`). It's like a /dev/null for variable assignments.

---

**Q14. Can Go programs have multiple return values?**

**Answer:** Yes, Go functions can return multiple values. This is how Go handles the (value, error) pattern — returning a result and an error together. Named return values are also possible — you name the return variables in the signature, and a "naked return" returns their current values.

---

**Q15. What is `init()` function in Go?**

**Answer:** `init()` is a special function that runs automatically when a package is initialized, before `main()`. Each file can have multiple `init()` functions. They're used for setup tasks — initializing variables, registering drivers, checking preconditions. You can't call `init()` directly.

---

**Q16. What is the difference between `==` and `reflect.DeepEqual`?**

**Answer:** `==` compares values directly — it works for basic types, structs (field by field), arrays, and pointers (address). It does NOT work for slices and maps (can only compare to nil). `reflect.DeepEqual` recursively compares all elements of slices, maps, structs, etc. Use `==` when possible (faster), `reflect.DeepEqual` for deep comparison of complex types.

---

**Q17. What happens if you close a channel that is already closed?**

**Answer:** Closing an already-closed channel causes a **panic**. Similarly, sending to a closed channel panics. But receiving from a closed channel is safe — it immediately returns the zero value and `false` for the ok flag. Rule: only the sender should close a channel, and only close it once.

---

**Q18. How are strings implemented in Go?**

**Answer:** In Go, a string is an immutable sequence of bytes (not characters). Internally it's a read-only slice of bytes — a pointer to a byte array and a length. Strings are UTF-8 encoded by default. You use `rune` (int32) to work with Unicode characters (code points) when you care about characters vs bytes. `len("hello")` returns bytes, `len([]rune("hello"))` returns characters.

---

---

## 8. Interview Questions — Intermediate

---

**Q19. Explain the Go memory model. What is a happens-before relationship?**

**Answer:** The Go memory model defines conditions under which a read of a variable can observe values written by a write. A **happens-before** relationship means that one operation is guaranteed to be visible to another. Operations in the same goroutine happen-before in the order written. Channel sends happen-before the corresponding receive. A `sync.Mutex` Unlock happens-before the next Lock. Without these guarantees, concurrent access can result in data races.

---

**Q20. What is a race condition and how do you prevent it?**

**Answer:** A race condition occurs when two or more goroutines access shared data concurrently and at least one is writing, causing unpredictable results. Prevention: (1) Use `sync.Mutex` or `sync.RWMutex` to protect shared state; (2) Use channels to communicate instead of sharing; (3) Use `sync/atomic` for simple counters; (4) Use `-race` flag to detect races. Go's principle: "Don't communicate by sharing memory; share memory by communicating."

---

**Q21. What is the difference between buffered and unbuffered channels?**

**Answer:** An **unbuffered** channel (`make(chan T)`) — the sender blocks until a receiver is ready, and vice versa. They're synchronized hand-offs. A **buffered** channel (`make(chan T, n)`) — the sender can put up to n values without blocking. Sends block only when the buffer is full; receives block only when empty. Use buffered channels to decouple producers from consumers.

---

**Q22. How does Go's garbage collector work?**

**Answer:** Go uses a **tri-color mark-and-sweep** concurrent GC. Objects are white (not reached), grey (reachable but children not scanned), or black (reachable and children scanned). The GC runs concurrently with the program — it pauses goroutines briefly for mark termination (stop-the-world pauses are very short, ~100μs). GOGC environment variable controls GC frequency (default 100 = trigger when heap doubles). `runtime.GC()` triggers a manual collection.

---

**Q23. What is interface embedding? Give an example.**

**Answer:** Interface embedding means including one interface inside another, combining their method sets. The `io.ReadWriter` interface combines `io.Reader` and `io.Writer` — any type implementing both Read and Write satisfies ReadWriter. Struct embedding works similarly — embedding a struct inside another "promotes" its fields and methods, giving you composition instead of inheritance.

---

**Q24. What is the `select` statement?**

**Answer:** `select` lets a goroutine wait on multiple channel operations simultaneously, choosing whichever one is ready. If multiple cases are ready, one is chosen at random. A `default` case makes it non-blocking. It's like a `switch` for channels and is the key tool for timeouts, cancellation, and multiplexing channels.

---

**Q25. Explain the difference between `panic` and `os.Exit`.**

**Answer:** `panic` starts unwinding the stack — deferred functions run before the goroutine terminates. If uncaught by `recover()`, it terminates the program with a stack trace. `os.Exit(code)` terminates the program immediately — deferred functions do NOT run. Use `panic` for truly unexpected errors (programming bugs). Use `os.Exit` for clean shutdown from main. Use `log.Fatal` (which calls `os.Exit(1)`) for fatal startup errors.

---

**Q26. How does `context.Context` work in Go?**

**Answer:** A `Context` carries a deadline, cancellation signal, and key-value data across API boundaries and goroutines. It forms a tree — a child context inherits the parent's cancellation. When `cancel()` is called, all children are cancelled too. Use `ctx.Done()` channel to detect cancellation. It's the standard way to handle request-scoped data, timeouts, and graceful shutdown in servers.

---

**Q27. What is the difference between Method Set of T and *T?**

**Answer:** The method set of a value type `T` includes only methods with value receivers. The method set of `*T` includes both value receiver AND pointer receiver methods. This affects what interfaces a type satisfies. If an interface requires pointer receivers, only `*T` implements it, not `T`. A concrete pointer value can call both, but the interface rules are strict about method sets.

---

**Q28. What is a function closure and what problems can it cause?**

**Answer:** A closure captures variables from the outer scope by reference. A common bug is in loops: ```go for i := 0; i < 3; i++ { go func() { fmt.Println(i) }() } ``` — all goroutines may print 3 because they share the same `i`. Fix: pass `i` as a parameter `go func(i int) { fmt.Println(i) }(i)` or shadow it with `i := i`.

---

**Q29. How does Go implement struct embedding vs inheritance?**

**Answer:** Go doesn't have inheritance. It uses **composition via embedding** — when you embed a struct, its fields and methods are promoted to the outer struct. You can override them by defining methods with the same name on the outer struct. Unlike inheritance, you can embed multiple structs, and there's no is-a relationship — just has-a. This avoids the problems of deep inheritance hierarchies.

---

**Q30. What are build constraints and when do you use them?**

**Answer:** Build constraints (tags) are comments at the top of a file that tell the compiler to include or exclude the file based on conditions: OS (`linux`, `windows`), architecture (`amd64`, `arm64`), Go version, or custom tags. Use them for: platform-specific code, test helpers, CGO code, or integration tests that should only run in CI. Syntax: `//go:build linux && !cgo`

---

**Q31. How does `sync.Pool` work and when should you use it?**

**Answer:** `sync.Pool` is a cache for temporary, reusable objects. When you need an object, call `Get()` — it returns one from the pool or creates new via `New()`. When done, call `Put()` to return it. The GC can clear the pool at any collection. Use it to reduce GC pressure for frequently allocated/freed objects like buffers, parsers, and connections. Don't use it for persistent objects or as a fixed-size pool.

---

**Q32. What is type assertion vs type conversion in Go?**

**Answer:** **Type conversion** changes a value's type — `int(3.14)`, `string(65)`. Both types must be compatible (numeric to numeric, etc.). **Type assertion** extracts the concrete type from an interface — `v.(string)`. It panics if wrong type (use comma-ok: `v, ok := i.(string)`). Type conversion is compile-time safe; type assertion checks at runtime.

---

---

## 9. Interview Questions — Advanced

---

**Q33. Explain Go's GMP scheduling model in detail.**

**Answer:** GMP = Goroutines, OS threads (Machines), Processors (logical CPUs). Each P maintains a local run queue of goroutines. An M (OS thread) must hold a P to execute goroutines. When a goroutine blocks on a syscall, its M is detached from P, and another M takes over the P for other goroutines. When a goroutine blocks on a channel or mutex, it's moved to a wait queue and the M continues with others. Work stealing: idle Ps steal goroutines from busy Ps. `GOMAXPROCS` controls number of Ps (defaults to CPU count).

---

**Q34. How does Go handle memory escape analysis?**

**Answer:** The compiler determines whether a variable lives on the stack or heap via escape analysis. Variables that don't escape (their address isn't stored beyond the function's lifetime) live on the stack — allocation and deallocation is free. Variables that escape (returned pointers, captured by goroutines, interface values) move to the heap and become GC'd. Run `go build -gcflags="-m"` to see escape decisions. Knowing this helps write allocation-efficient code.

---

**Q35. What are the differences between `channel` and `sync.Mutex` for protecting shared state?**

**Answer:** **Mutex**: simpler for protecting a piece of state that multiple goroutines need to read/write. Low overhead, broadly applicable. Prefer when: pure data protection without coordination logic. **Channel**: better when goroutines need to coordinate, communicate, pass ownership of data, or when the flow of data is the core of the program. Channels add ordering and backpressure naturally. Rule: if you're protecting state → Mutex; if you're communicating/coordinating → channels.

---

**Q36. How do you implement a generic constraint with interface methods in Go 1.18+?**

**Answer:** In Go 1.18+, constraints can include both type sets (union of types) AND method requirements:
```go
type Stringer interface {
    String() string
}
type StringerOrInt interface {
    ~int | ~string
}
// ~ means "underlying type" — includes named types based on int
type Numeric interface {
    ~int | ~int8 | ~int16 | ~int32 | ~int64 | ~float32 | ~float64
}
func Min[T Numeric](a, b T) T {
    if a < b { return a }
    return b
}
```

---

**Q37. Explain `sync.Once` and when to use it vs `init()`.**

**Answer:** `sync.Once` ensures a function runs exactly once, even with concurrent callers. It's lazy — runs on first call. `init()` runs at program startup eagerly. Use `sync.Once` for: lazy initialization (expensive resources only needed if used), singletons, registrations that must happen once. Use `init()` for: guaranteed startup initialization, driver registration, package-level variable setup that all code in the package needs.

---

**Q38. What is a data race vs a logical race? How does the race detector help?**

**Answer:** A **data race** is concurrent unsynchronized access to memory (at least one write) — the race detector catches these with `-race` flag using instrumentation. A **logical race** (TOCTOU — time-of-check-time-of-use) is when the logic is wrong even with synchronization — e.g., checking a map key then using it without holding the lock continuously. The race detector only catches data races, not logical races.

---

**Q39. How would you implement a graceful HTTP server shutdown?**

**Answer:**
```go
srv := &http.Server{Addr: ":8080", Handler: mux}
go func() {
    if err := srv.ListenAndServe(); err != http.ErrServerClosed {
        log.Fatal(err)
    }
}()

// Wait for interrupt signal
quit := make(chan os.Signal, 1)
signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
<-quit

ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()
srv.Shutdown(ctx) // stops accepting new connections, waits for active to finish
```

---

**Q40. What is the `reflect` package and what are its performance implications?**

**Answer:** `reflect` allows runtime inspection and manipulation of types and values. It's used by `encoding/json`, ORMs, and test frameworks. Performance: reflection is 10–100x slower than direct code due to interface boxing, pointer chasing, and bypassing compiler optimizations. No compile-time type safety. Avoid in hot paths. Prefer code generation (via `go generate`) over reflection in performance-critical code.

---

**Q41. Explain channels and goroutine leaks. How do you prevent them?**

**Answer:** A goroutine leak happens when a goroutine is stuck waiting on a channel that will never receive/send, or waiting on unreachable objects — it never exits and is never GC'd. Prevention: (1) Always use a `done`/`ctx.Done()` channel for goroutine cancellation; (2) Use `context.WithTimeout/Cancel`; (3) Use `select` with `default` or timeout cases; (4) Ensure channels are always closed; (5) Monitor goroutine count with `runtime.NumGoroutine()`. Tools: goleak library for testing.

---

**Q42. What are the differences between Go modules and GOPATH?**

**Answer:** **GOPATH** (pre-Go 1.11) — all code lives in a single workspace directory (`$GOPATH/src`). Difficult version management. **Go Modules** (Go 1.11+, default since 1.16) — each project has its own `go.mod` defining module path and dependencies with exact versions. Code can live anywhere. Dependencies are in a module cache (`$GOPATH/pkg/mod`). `go.sum` records cryptographic hashes for security. Modules support semantic versioning, minimal version selection (MVS), and `replace` directives.

---

**Q43. What is minimal version selection (MVS) in Go modules?**

**Answer:** MVS is Go's dependency resolution algorithm. Instead of using the latest compatible version (like npm/pip), Go picks the **minimum version** that satisfies all requirements. This means: builds are reproducible, upgrades are explicit (you must opt-in), and dependency graphs are deterministic. If package A requires lib v1.2 and package B requires lib v1.3, Go uses v1.3 (minimum sufficient). This prevents "dependency hell" from surprise upgrades.

---

**Q44. How does Go's interface nil trap work?**

**Answer:** A famous gotcha: an interface value is nil only if BOTH its type and value are nil. If you assign a typed nil pointer to an interface, the interface is NOT nil (it has a type):
```go
var p *MyError = nil
var err error = p     // err != nil !! (type is *MyError, value is nil)
if err != nil { ... } // this RUNS!
```
Fix: return `error` directly instead of a concrete typed nil, or check the concrete type. This is why you should return `nil` not a zero-value concrete error type.

---

**Q45. How do you write concurrent-safe code using channels (CSP style)?**

**Answer:** Communicating Sequential Processes (CSP) — instead of sharing mutable state and locking, each piece of state is owned by one goroutine, and others communicate via channels:
```go
// One goroutine owns the state
type StateManager struct {
    getCh  chan getReq
    setCh  chan setReq
}
// Only the state goroutine reads/writes the map
go func() {
    state := make(map[string]int)
    for {
        select {
        case req := <-sm.getCh:
            req.reply <- state[req.key]
        case req := <-sm.setCh:
            state[req.key] = req.value
        }
    }
}()
```

---

**Q46. What is the `unsafe` package and when should it be used?**

**Answer:** `unsafe` bypasses Go's type system — allows arbitrary pointer manipulation, reading memory layouts, and converting between pointer types. Used by: `reflect`, `sync/atomic`, certain serialization libraries for speed. Risks: undefined behavior, breaks garbage collector, not portable, may crash. Use only when: absolute performance requirements, interfacing with C/OS, or Go's type system truly cannot express what you need. Always document why it's necessary.

---

**Q47. How would you implement a rate limiter in Go?**

**Answer:**
```go
// Token bucket using time.Ticker
limiter := time.NewTicker(200 * time.Millisecond) // 5 req/sec
defer limiter.Stop()

func makeRequest(url string) {
    <-limiter.C // wait for token
    http.Get(url)
}

// Bursty: allow up to 3 simultaneous then rate-limit
burstyLimiter := make(chan time.Time, 3)
for i := 0; i < 3; i++ {
    burstyLimiter <- time.Now()
}
go func() {
    for t := range time.Tick(200 * time.Millisecond) {
        burstyLimiter <- t
    }
}()
// golang.org/x/time/rate provides a production-ready token bucket
```

---

**Q48. What is `go:generate` and how is it used?**

**Answer:** `//go:generate command` is a special comment that `go generate` runs before building. It's used to run code generation tools: `stringer` (String() for enums), `mockgen` (mock interfaces for tests), `protoc` (Protocol Buffers), `easyjson` (fast JSON). It makes generated code trackable in source control and reproducible. Run with `go generate ./...` before building or in CI.

---

**Q49. How does Go handle dependency injection?**

**Answer:** Go favors **constructor injection** and **interface-based** DI without a container:
```go
type UserService struct {
    repo UserRepository // interface
    log  Logger
}
func NewUserService(repo UserRepository, log Logger) *UserService {
    return &UserService{repo: repo, log: log}
}
```
For larger apps, frameworks like Wire (Google, compile-time) or fx (Uber, runtime) automate wiring. Go's interface system makes mocking easy for testing — inject a mock UserRepository in tests, real one in production.

---

**Q50. What is Go's approach to error handling patterns — sentinel errors vs error types vs wrapped errors?**

**Answer:**
- **Sentinel errors** (`var ErrNotFound = errors.New("not found")`) — simple, check with `errors.Is()`. Good for expected, well-known conditions.
- **Error types** (custom struct implementing `error`) — carry additional context (field name, status code). Check with `errors.As()`.
- **Wrapped errors** (`fmt.Errorf("op: %w", err)`) — add context to an error while preserving the original for `errors.Is/As`. The recommended modern approach.
- **Error groups** (`golang.org/x/sync/errgroup`) — run concurrent operations and collect first error.
- Best practice: Always add context when wrapping, avoid wrapping the same error multiple times, define sentinel errors in the package that returns them.

---

---

## Quick Reference — Key Concepts Summary

| Concept | Simple Definition |
|---------|-------------------|
| Goroutine | Lightweight, concurrent function managed by Go runtime |
| Channel | Typed pipe for goroutines to communicate safely |
| Interface | A set of methods any type can implicitly satisfy |
| Defer | Run a function just before current function returns |
| Panic/Recover | Go's exception mechanism — throw and catch |
| Closure | Function that remembers variables from outer scope |
| Pointer | Variable that stores memory address of another variable |
| Struct | Custom type grouping related fields together |
| Embedding | Composition by including one type inside another |
| Slice | Dynamic, resizable view into an array |
| Module | Unit of versioned Go packages with go.mod file |
| Context | Carries deadline, cancellation, and values across goroutines |
| Mutex | Lock ensuring one goroutine accesses shared data at a time |
| WaitGroup | Wait for a group of goroutines to finish |
| select | Wait on multiple channel operations simultaneously |
| iota | Auto-incrementing constant generator |
| Generics | Write type-safe code that works with multiple types |
| init() | Package initialization function, runs before main() |
| GC | Automatic memory management via mark-and-sweep |
| GMP Model | Go's goroutine scheduler: Goroutine-Machine-Processor |

---

*Last updated: March 2026 | Go version: 1.22+*
