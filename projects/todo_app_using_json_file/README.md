# Todo App — Setup and Run Project

A command-line Todo application written in Go that performs full CRUD operations on a local JSON file.

## Prerequisites

- [Go](https://golang.org/dl/) 1.22 or higher installed on your machine.
- Run `go version` in your terminal to confirm.

## Project Structure

```
todo_app_using_json_file/
├── go.mod        // Module definition and dependencies
├── go.sum        // Dependency checksums
├── main.go       // All application logic
├── todo.json     // Data file (auto-created if missing)
└── README.md     // This file
```

## Dependencies

| Package | Purpose |
|---|---|
| `github.com/ttacon/chalk` | Colored terminal output (green for success, red for errors, cyan for headers, etc.) |

## Setup

1. Clone or navigate to the project folder:
   ```bash
   cd projects/todo_app_using_json_file
   ```

2. Download all dependencies:
   ```bash
   go mod tidy
   ```

## Run

```bash
go run main.go
```

## Build and Run as Binary

```bash
go build -o todo_app
./todo_app
```

## Usage

Once running, a numbered menu is displayed:

```
========= Todo App =========
1. Create a new todo
2. List all todos
3. View a todo by ID
4. Update a todo
5. Delete a todo
6. Exit
============================
```

- Enter the number of the operation you want to perform and press **Enter**.
- Follow the on-screen prompts to provide a title or ID.
- All data is persisted to `todo.json` automatically after every operation.
- If `todo.json` does not exist, the app creates it automatically on first run.

---

# Todo App — Go Concepts Used

## 1. Package & Imports
- `package main` marks the entry point of the program.
- Multiple standard library packages are imported together in a grouped import block.

## 2. Constants
- A package-level constant is declared using `const` to store the JSON file path.

## 3. Structs
- A custom `Todo` type is defined using `struct` to hold the fields of each todo item.
- **Struct tags** are used on each field to control how the struct is serialized to and deserialized from JSON (e.g., mapping Go field names to JSON key names).

## 4. Functions
- Multiple named functions are defined, each responsible for a single operation (create, read, update, delete).
- **Multiple return values** are used — functions return both a result and an error value together.
- Functions accept parameters including pointers to pass references instead of copies.

## 5. Pointers
- Pointer types are used when passing the scanner to functions so the same scanner instance is shared.
- The address-of operator is used to pass a variable by reference to JSON decoding functions.

## 6. Slices
- Slices are used to hold the list of todos loaded from the file.
- `append()` is used to add a new todo to an existing slice.
- An empty slice literal is used to build a new list when deleting an item.

## 7. For Loop & Range
- `for range` is used to iterate over slices with both the index and the value.
- The blank identifier `_` is used to ignore the index when it is not needed.
- An infinite `for` loop runs the main menu, exited using `break`.

## 8. Error Handling
- Go's idiomatic pattern of returning an `error` as the last return value is used throughout.
- Every error is checked explicitly with `if err != nil` immediately after the call.
- Errors are returned up the call stack with `return nil, err` so callers can handle them.
- `os.IsNotExist()` is used to distinguish a missing file error from other errors.

## 9. Type Conversion
- `strconv.Atoi` converts a string input from the user into an integer ID.
- Explicit conversions between `string` and `[]byte` are used when reading and writing file data.

## 10. Struct Literal Initialization
- New `Todo` values are created using named field initialization, setting each field by name for clarity.

## 11. JSON Encoding & Decoding
- `json.Unmarshal` decodes raw JSON bytes from the file into a Go slice of structs.
- `json.MarshalIndent` encodes the slice of structs back into formatted JSON bytes for writing to the file.
- Struct tags drive the mapping between Go field names and JSON key names.

## 12. File I/O
- `os.Stat` checks whether the JSON file exists before trying to read it.
- `os.ReadFile` reads the entire file contents into memory at once.
- `os.WriteFile` writes the entire updated contents back to the file at once.
- A file permission mode is passed when writing to control who can read and write the file.

## 13. String Operations
- `strings.TrimSpace` removes leading and trailing whitespace from user input.
- `strings.ToLower` normalises user input to lowercase for consistent comparisons.

## 14. Time
- `time.Now()` gets the current timestamp.
- `.Format(time.RFC3339)` formats the timestamp as a standard ISO 8601 string for storage.

## 15. Buffered I/O
- `bufio.NewScanner` wraps `os.Stdin` to read user input line by line.
- This correctly handles input that contains spaces, unlike `fmt.Scan`.

## 16. Formatted Output
- `fmt.Println` prints a line with a newline.
- `fmt.Printf` prints formatted output using verbs like `%d` for integers, `%s` for strings, and `%-4d` for left-aligned integer padding.
- `fmt.Print` prints without a trailing newline, used for inline prompts.
