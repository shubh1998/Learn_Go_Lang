package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/ttacon/chalk"
)

const jsonFilePath = "./todo.json"

// Todo represents a single todo item stored in the JSON file.
type Todo struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// loadTodos reads all todos from the JSON file.
// If the file does not exist, it creates an empty one and returns an empty slice.
func loadTodos() ([]Todo, error) {
	_, statErr := os.Stat(jsonFilePath)

	if os.IsNotExist(statErr) {
		fmt.Println(chalk.Yellow.Color("todo.json not found. Creating a new empty file..."))
		emptyData := []byte("[]")
		writeErr := os.WriteFile(jsonFilePath, emptyData, 0644)
		if writeErr != nil {
			return nil, writeErr
		}
		return []Todo{}, nil
	}

	data, readErr := os.ReadFile(jsonFilePath)
	if readErr != nil {
		return nil, readErr
	}

	trimmed := strings.TrimSpace(string(data))
	if len(trimmed) == 0 {
		return []Todo{}, nil
	}

	var todos []Todo
	unmarshalErr := json.Unmarshal(data, &todos)
	if unmarshalErr != nil {
		return nil, unmarshalErr
	}

	return todos, nil
}

// saveTodos writes the entire todos slice to the JSON file with indentation.
func saveTodos(todos []Todo) error {
	data, marshalErr := json.MarshalIndent(todos, "", "    ")
	if marshalErr != nil {
		return marshalErr
	}

	writeErr := os.WriteFile(jsonFilePath, data, 0644)
	if writeErr != nil {
		return writeErr
	}

	return nil
}

// generateNextID returns the next available ID by finding the current highest ID and adding 1.
func generateNextID(todos []Todo) int {
	maxID := 0
	for _, todo := range todos {
		if todo.ID > maxID {
			maxID = todo.ID
		}
	}
	return maxID + 1
}

// createTodo prompts the user for a title and adds a new todo to the JSON file.
func createTodo(scanner *bufio.Scanner) {
	fmt.Print("Enter todo title: ")
	scanner.Scan()
	title := strings.TrimSpace(scanner.Text())

	if title == "" {
		fmt.Println(chalk.Red.Color("Error: Title cannot be empty."))
		return
	}

	todos, loadErr := loadTodos()
	if loadErr != nil {
		fmt.Println(chalk.Red.Color("Error loading todos: ") + loadErr.Error())
		return
	}

	now := time.Now().Format(time.RFC3339)
	newID := generateNextID(todos)

	newTodo := Todo{
		ID:        newID,
		Title:     title,
		Completed: false,
		CreatedAt: now,
		UpdatedAt: now,
	}

	todos = append(todos, newTodo)

	saveErr := saveTodos(todos)
	if saveErr != nil {
		fmt.Println(chalk.Red.Color("Error saving todos: ") + saveErr.Error())
		return
	}

	fmt.Printf(chalk.Green.Color("Todo created successfully with ID: %d\n"), newID)
}

// listTodos reads and prints all todos from the JSON file.
func listTodos() {
	todos, loadErr := loadTodos()
	if loadErr != nil {
		fmt.Println(chalk.Red.Color("Error loading todos: ") + loadErr.Error())
		return
	}

	if len(todos) == 0 {
		fmt.Println(chalk.Yellow.Color("No todos found."))
		return
	}

	fmt.Println(chalk.Cyan.Color("\n--- All Todos ---"))
	for _, todo := range todos {
		status := chalk.Yellow.Color("[ ]")
		if todo.Completed {
			status = chalk.Green.Color("[x]")
		}
		fmt.Printf("ID: %-4d  %s  %s\n", todo.ID, status, todo.Title)
		fmt.Printf("          Created: %s  |  Updated: %s\n", chalk.Blue.Color(todo.CreatedAt), chalk.Blue.Color(todo.UpdatedAt))
	}
	fmt.Println(chalk.Cyan.Color("-----------------"))
}

// readTodo prompts the user for an ID and prints the details of that single todo.
func readTodo(scanner *bufio.Scanner) {
	fmt.Print("Enter todo ID to view: ")
	scanner.Scan()
	idStr := strings.TrimSpace(scanner.Text())

	id, convErr := strconv.Atoi(idStr)
	if convErr != nil {
		fmt.Println(chalk.Red.Color("Error: Invalid ID. Please enter a valid number."))
		return
	}

	todos, loadErr := loadTodos()
	if loadErr != nil {
		fmt.Println(chalk.Red.Color("Error loading todos: ") + loadErr.Error())
		return
	}

	for _, todo := range todos {
		if todo.ID == id {
			status := chalk.Yellow.Color("Not Completed")
			if todo.Completed {
				status = chalk.Green.Color("Completed")
			}
			fmt.Println(chalk.Cyan.Color("\n--- Todo Details ---"))
			fmt.Printf("ID        : %d\n", todo.ID)
			fmt.Printf("Title     : %s\n", todo.Title)
			fmt.Printf("Status    : %s\n", status)
			fmt.Printf("Created At: %s\n", chalk.Blue.Color(todo.CreatedAt))
			fmt.Printf("Updated At: %s\n", chalk.Blue.Color(todo.UpdatedAt))
			fmt.Println(chalk.Cyan.Color("--------------------"))
			return
		}
	}

	fmt.Printf(chalk.Red.Color("Error: Todo with ID %d not found.\n"), id)
}

// updateTodo prompts the user for an ID, then allows updating the title and completed status.
func updateTodo(scanner *bufio.Scanner) {
	fmt.Print("Enter todo ID to update: ")
	scanner.Scan()
	idStr := strings.TrimSpace(scanner.Text())

	id, convErr := strconv.Atoi(idStr)
	if convErr != nil {
		fmt.Println(chalk.Red.Color("Error: Invalid ID. Please enter a valid number."))
		return
	}

	todos, loadErr := loadTodos()
	if loadErr != nil {
		fmt.Println(chalk.Red.Color("Error loading todos: ") + loadErr.Error())
		return
	}

	foundIndex := -1
	for i, todo := range todos {
		if todo.ID == id {
			foundIndex = i
			break
		}
	}

	if foundIndex == -1 {
		fmt.Printf(chalk.Red.Color("Error: Todo with ID %d not found.\n"), id)
		return
	}

	fmt.Printf("Current title: %s\n", todos[foundIndex].Title)
	fmt.Print("Enter new title (press Enter to keep current): ")
	scanner.Scan()
	newTitle := strings.TrimSpace(scanner.Text())

	if newTitle != "" {
		todos[foundIndex].Title = newTitle
	}

	currentStatus := "not completed"
	if todos[foundIndex].Completed {
		currentStatus = "completed"
	}
	fmt.Printf("Current status: %s\n", currentStatus)
	fmt.Print("Mark as completed? (yes / no, press Enter to keep current): ")
	scanner.Scan()
	completedInput := strings.TrimSpace(strings.ToLower(scanner.Text()))

	if completedInput == "yes" {
		todos[foundIndex].Completed = true
	} else if completedInput == "no" {
		todos[foundIndex].Completed = false
	}

	todos[foundIndex].UpdatedAt = time.Now().Format(time.RFC3339)

	saveErr := saveTodos(todos)
	if saveErr != nil {
		fmt.Println(chalk.Red.Color("Error saving todos: ") + saveErr.Error())
		return
	}

	fmt.Printf(chalk.Green.Color("Todo with ID %d updated successfully.\n"), id)
}

// deleteTodo prompts the user for an ID and removes that todo from the JSON file.
func deleteTodo(scanner *bufio.Scanner) {
	fmt.Print("Enter todo ID to delete: ")
	scanner.Scan()
	idStr := strings.TrimSpace(scanner.Text())

	id, convErr := strconv.Atoi(idStr)
	if convErr != nil {
		fmt.Println(chalk.Red.Color("Error: Invalid ID. Please enter a valid number."))
		return
	}

	todos, loadErr := loadTodos()
	if loadErr != nil {
		fmt.Println(chalk.Red.Color("Error loading todos: ") + loadErr.Error())
		return
	}

	foundIndex := -1
	for i, todo := range todos {
		if todo.ID == id {
			foundIndex = i
			break
		}
	}

	if foundIndex == -1 {
		fmt.Printf(chalk.Red.Color("Error: Todo with ID %d not found.\n"), id)
		return
	}

	updatedTodos := []Todo{}
	for i, todo := range todos {
		if i != foundIndex {
			updatedTodos = append(updatedTodos, todo)
		}
	}

	saveErr := saveTodos(updatedTodos)
	if saveErr != nil {
		fmt.Println(chalk.Red.Color("Error saving todos: ") + saveErr.Error())
		return
	}

	fmt.Printf(chalk.Green.Color("Todo with ID %d deleted successfully.\n"), id)
}

// printMenu displays the main menu options to the user.
func printMenu() {
	fmt.Println(chalk.Cyan.Color("\n========= Todo App ========="))
	fmt.Println(chalk.White.Color("1. Create a new todo"))
	fmt.Println(chalk.White.Color("2. List all todos"))
	fmt.Println(chalk.White.Color("3. View a todo by ID"))
	fmt.Println(chalk.White.Color("4. Update a todo"))
	fmt.Println(chalk.White.Color("5. Delete a todo"))
	fmt.Println(chalk.White.Color("6. Exit"))
	fmt.Println(chalk.Cyan.Color("============================"))
	fmt.Print("Choose an option (1-6): ")
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println(chalk.Cyan.Color("Welcome to the Todo App!"))

	for {
		printMenu()
		scanner.Scan()
		choice := strings.TrimSpace(scanner.Text())

		if choice == "1" {
			createTodo(scanner)
		} else if choice == "2" {
			listTodos()
		} else if choice == "3" {
			readTodo(scanner)
		} else if choice == "4" {
			updateTodo(scanner)
		} else if choice == "5" {
			deleteTodo(scanner)
		} else if choice == "6" {
			fmt.Println(chalk.Cyan.Color("Goodbye!"))
			break
		} else {
			fmt.Println(chalk.Red.Color("Invalid option. Please choose a number between 1 and 6."))
		}
	}
}
