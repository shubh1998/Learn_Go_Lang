package main

import (
	"errors"
	"fmt"
	"math"
	"strconv"
)

// ─────────────────────────────────────────────────────────────────────────────
// CONCEPT 1: Basic Error — errors.New
// ─────────────────────────────────────────────────────────────────────────────
// errors.New creates a simple, immutable error value with a fixed message.
// It is the most straightforward way to signal that something went wrong.
// Use it for sentinel / package-level errors that carry no dynamic data.

// divide returns a / b, or an error if b is zero.
// The second return value (error) is nil on success — callers must always
// check it before using the first return value.
func divide(a, b float64) (float64, error) {
	if b == 0 {
		// errors.New allocates a new error with a static message.
		// Every call to errors.New produces a distinct error value.
		return 0, errors.New("division by zero")
	}
	return a / b, nil // nil means no error occurred
}

func basicError() {
	fmt.Println("\n── Concept 1: Basic Error (errors.New) ──")

	// Call divide with b=0 to trigger the error path.
	result, err := divide(10, 0)
	if err != nil {
		// err.Error() returns the string passed to errors.New.
		fmt.Println("Error:", err) // Error: division by zero
		return
	}
	fmt.Println("Result:", result)

	// Call divide with valid inputs — err will be nil.
	result, err = divide(10, 2)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Result:", result) // Result: 5
}

// ─────────────────────────────────────────────────────────────────────────────
// CONCEPT 2: Formatted Error — fmt.Errorf
// ─────────────────────────────────────────────────────────────────────────────
// fmt.Errorf lets you embed runtime values directly inside the error message,
// making it far more descriptive than a static errors.New string.

// sqrt returns the square root of n, or an error if n is negative.
// fmt.Errorf works like fmt.Sprintf but always returns an error value,
// allowing the message to embed the bad input for better diagnostics.
func sqrt(n float64) (float64, error) {
	if n < 0 {
		// %.2f formats the float to 2 decimal places inside the error string.
		return 0, fmt.Errorf("sqrt: cannot take square root of negative number %.2f", n)
	}
	return math.Sqrt(n), nil
}

func formattedError() {
	fmt.Println("\n── Concept 2: Formatted Error (fmt.Errorf) ──")

	// Trigger the error branch: -9 is negative.
	_, err := sqrt(-9)
	if err != nil {
		// The message will include the actual value: "... -9.00"
		fmt.Println("Error:", err)
	}

	// Happy path: blank-identifier _ discards the (nil) error.
	val, _ := sqrt(16)
	fmt.Println("sqrt(16) =", val)
}

// ─────────────────────────────────────────────────────────────────────────────
// CONCEPT 3: Sentinel Errors
// ─────────────────────────────────────────────────────────────────────────────
// Sentinel errors are package-level error variables declared with errors.New.
// Callers compare against them using errors.Is to make error-checking explicit
// and decoupled from string matching — the standard Go pattern.

var (
	ErrNotFound   = errors.New("record not found")
	ErrPermission = errors.New("permission denied")
)

// findUser looks up a user by id. It returns ErrNotFound (the sentinel)
// when no matching record exists, letting callers distinguish "not found"
// from any other unexpected error without parsing error strings.
func findUser(id int) (string, error) {
	users := map[int]string{1: "Alice", 2: "Bob"}
	user, ok := users[id]
	if ok {
		return user, nil // found — return the name and a nil error
	}
	// Return the package-level sentinel directly.
	// Callers must use errors.Is, not ==, to stay compatible with wrapping.
	return "", ErrNotFound
}

func sentinelErrors() {
	fmt.Println("\n── Concept 3: Sentinel Errors ──")

	// id 99 does not exist → findUser returns ErrNotFound.
	_, err := findUser(99)
	// errors.Is(err, ErrNotFound) returns true even if err is wrapped.
	if errors.Is(err, ErrNotFound) {
		fmt.Println("Handled: user does not exist") // this path fires
	}

	// id 1 exists → err is nil.
	name, err := findUser(1)
	if err == nil {
		fmt.Println("Found user:", name)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// CONCEPT 4: Custom Error Types
// ─────────────────────────────────────────────────────────────────────────────
// Implement the built-in `error` interface (one method: Error() string) to
// carry structured, typed data alongside the error message.
// Callers can then use errors.As to extract that structured data.

type ValidationError struct {
	Field   string
	Message string
}

// Error satisfies the built-in error interface.
// Returning a pointer receiver (*ValidationError) is idiomatic because
// it allows the struct to be mutated later and works correctly with errors.As.
func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error on field '%s': %s", e.Field, e.Message)
}

type NetworkError struct {
	Code    int
	Address string
}

// Error satisfies the error interface for NetworkError.
// The method embeds both the numeric code and the address so log output
// contains everything needed to diagnose the failure.
func (e *NetworkError) Error() string {
	return fmt.Sprintf("network error %d connecting to %s", e.Code, e.Address)
}

// validateAge returns a *ValidationError when age is out of the valid range,
// or nil when the value is acceptable.
func validateAge(age int) error {
	if age < 0 {
		// Populate both fields so the caller knows exactly what failed and why.
		return &ValidationError{Field: "age", Message: "must be non-negative"}
	}
	if age > 150 {
		return &ValidationError{Field: "age", Message: "unrealistically large value"}
	}
	return nil // age is valid
}

func customErrorTypes() {
	fmt.Println("\n── Concept 4: Custom Error Types ──")

	// -5 is negative, so validateAge returns a *ValidationError.
	err := validateAge(-5)
	if err != nil {
		// err.Error() prints the human-readable message.
		fmt.Println("Error:", err)

		// errors.As walks the error chain and, if it finds a *ValidationError,
		// assigns it to ve so we can read its structured fields.
		var ve *ValidationError
		if errors.As(err, &ve) {
			fmt.Printf("  Field: %s | Reason: %s\n", ve.Field, ve.Message)
		}
	}

	// Demonstrate NetworkError independently — just printing its message.
	netErr := &NetworkError{Code: 503, Address: "api.example.com:443"}
	fmt.Println("Network error:", netErr)
}

// ─────────────────────────────────────────────────────────────────────────────
// CONCEPT 5: Error Wrapping (%w) and Unwrapping
// ─────────────────────────────────────────────────────────────────────────────
// fmt.Errorf with the %w verb wraps an existing error, preserving the whole
// chain. errors.Is traverses that chain; errors.As extracts a typed value
// anywhere in it. This lets higher-level callers still inspect root causes
// without leaking implementation details through string parsing.

// readConfig simulates reading a configuration file.
// It wraps the low-level error with %w so callers can still inspect the
// original error while readConfig adds its own context to the message.
func readConfig(path string) error {
	// Simulate a low-level OS-style error (no actual file I/O here).
	baseErr := fmt.Errorf("open %s: no such file or directory", path)
	// %w (wrap verb) embeds baseErr inside a new error.
	// The resulting error prints both messages and allows unwrapping.
	return fmt.Errorf("readConfig: %w", baseErr)
}

// loadApp wraps the error from readConfig with its own context layer,
// building a chain: loadApp → readConfig → base OS error.
func loadApp() error {
	if err := readConfig("/etc/app/config.yaml"); err != nil {
		// Each layer prepends its own name, producing a descriptive trace.
		return fmt.Errorf("loadApp: %w", err)
	}
	return nil
}

func errorWrapping() {
	fmt.Println("\n── Concept 5: Error Wrapping & Unwrapping (%w) ──")

	err := loadApp()
	if err != nil {
		// err.Error() prints the full chain: "loadApp: readConfig: open ..."
		fmt.Println("Top-level error:", err)

		// errors.Unwrap peels exactly one layer of wrapping.
		// Repeated calls walk down to the root cause.
		inner := errors.Unwrap(err)
		fmt.Println("Unwrapped once: ", inner)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// CONCEPT 6: errors.Is — identity check through a chain
// ─────────────────────────────────────────────────────────────────────────────
// errors.Is walks the entire error chain and returns true if any error in the
// chain matches the target (by value equality or a custom Is method).

var ErrDatabase = errors.New("database error")

// queryDB simulates a database call that fails with a wrapped ErrDatabase.
// Two levels of wrapping are applied to show that errors.Is digs through all
// of them — not just the outermost error.
func queryDB() error {
	// Inner wrap: timeout context around the sentinel.
	// Outer wrap: queryDB context around the timeout error.
	return fmt.Errorf("queryDB: %w", fmt.Errorf("timeout: %w", ErrDatabase))
}

func errorsIs() {
	fmt.Println("\n── Concept 6: errors.Is (chain identity check) ──")

	err := queryDB()
	// err.Error() → "queryDB: timeout: database error"
	fmt.Println("err:", err)

	// errors.Is calls Unwrap() repeatedly until it either finds ErrDatabase
	// or exhausts the chain. Returns true here because ErrDatabase is at the root.
	fmt.Println("errors.Is(err, ErrDatabase):", errors.Is(err, ErrDatabase)) // true
}

// ─────────────────────────────────────────────────────────────────────────────
// CONCEPT 7: errors.As — type extraction through a chain
// ─────────────────────────────────────────────────────────────────────────────
// errors.As walks the chain and, when it finds an error whose concrete type
// is assignable to the target pointer, copies it there and returns true.

// processInput tries to parse raw as an integer.
// It wraps any parse error with context so callers know which layer failed,
// while still allowing errors.As to reach the underlying *strconv.NumError.
func processInput(raw string) error {
	// strconv.Atoi returns a *strconv.NumError on failure.
	_, err := strconv.Atoi(raw)
	if err != nil {
		// %w preserves the *strconv.NumError inside the new error.
		return fmt.Errorf("processInput: %w", err)
	}
	return nil
}

func errorsAs() {
	fmt.Println("\n── Concept 7: errors.As (type extraction from chain) ──")

	// "abc" cannot be parsed as int → strconv.NumError is returned and wrapped.
	err := processInput("abc")
	if err != nil {
		fmt.Println("Error:", err)

		// errors.As walks the chain looking for a *strconv.NumError.
		// When found, it assigns the value to numErr so we can read its fields.
		var numErr *strconv.NumError
		if errors.As(err, &numErr) {
			// numErr.Func is the stdlib function name ("Atoi"),
			// numErr.Num is the original input string, numErr.Err is the base cause.
			fmt.Printf("  Func: %s | Input: %q | Err: %v\n",
				numErr.Func, numErr.Num, numErr.Err)
		}
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// CONCEPT 8: errors.Join (Go 1.20+)
// ─────────────────────────────────────────────────────────────────────────────
// errors.Join combines multiple errors into one. The resulting error's Error()
// method concatenates the messages; errors.Is / errors.As probe every child.

// validateForm collects every field error into a slice, then merges them
// with errors.Join. This means a single call surfaces all problems at once
// instead of stopping at the first failure — ideal for form/API validation.
func validateForm(name, email string, age int) error {
	var errs []error // accumulate all violations before returning

	if name == "" {
		errs = append(errs, errors.New("name: must not be empty"))
	}
	if email == "" {
		errs = append(errs, errors.New("email: must not be empty"))
	}
	if age < 18 {
		// Embed the actual value for a more actionable message.
		errs = append(errs, fmt.Errorf("age: must be at least 18, got %d", age))
	}

	// errors.Join returns nil when errs is empty (all validations passed).
	// When non-empty, the joined error's Error() concatenates each message
	// with newlines; errors.Is / errors.As probe every child independently.
	return errors.Join(errs...)
}

func errorsJoin() {
	fmt.Println("\n── Concept 8: errors.Join (multiple errors) ──")

	// All three fields are invalid — three errors will be joined.
	err := validateForm("", "", 15)
	if err != nil {
		fmt.Println("Validation failed:\n" + err.Error())
	}

	// All fields valid → errors.Join returns nil.
	err = validateForm("Alice", "alice@example.com", 25)
	if err == nil {
		fmt.Println("Validation passed!")
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// CONCEPT 9: Custom Is / As methods on error types
// ─────────────────────────────────────────────────────────────────────────────
// You can control how errors.Is or errors.As match your type by defining
// Is(target error) bool or As(target any) bool on your error struct.
// This is useful for matching by category rather than exact value.

type HTTPError struct {
	StatusCode int
	Status     string
}

// Error satisfies the error interface, printing the numeric code and text.
func (e *HTTPError) Error() string {
	return fmt.Sprintf("HTTP %d: %s", e.StatusCode, e.Status)
}

// Is defines custom equality for HTTPError.
// errors.Is calls this method when comparing two errors of this type.
// Here we match on StatusCode only, so any 404 HTTPError equals ErrNotFoundHTTP
// regardless of the Status string — enabling category-level matching.
func (e *HTTPError) Is(target error) bool {
	// Type-assert target to *HTTPError; if it's a different type, not equal.
	t, ok := target.(*HTTPError)
	if !ok {
		return false
	}
	// Two HTTPErrors are considered equal if they share the same status code.
	return e.StatusCode == t.StatusCode
}

// ErrNotFoundHTTP is the sentinel used as the comparison target in errors.Is.
// Its Status field is ignored during matching (see the Is method above).
var ErrNotFoundHTTP = &HTTPError{StatusCode: 404, Status: "Not Found"}

// fetchResource simulates an HTTP GET. For id == 0 it wraps a 404 HTTPError,
// demonstrating that the custom Is method works through wrapping too.
func fetchResource(id int) error {
	if id == 0 {
		// The Status here differs from ErrNotFoundHTTP.Status, but Is still matches
		// because both share StatusCode 404.
		return fmt.Errorf("fetchResource: %w", &HTTPError{StatusCode: 404, Status: "Resource Missing"})
	}
	return nil
}

func customIsAs() {
	fmt.Println("\n── Concept 9: Custom Is method on error type ──")

	err := fetchResource(0) // triggers the 404 path

	// errors.Is finds the wrapped *HTTPError, calls its Is method,
	// and returns true because both have StatusCode 404.
	if errors.Is(err, ErrNotFoundHTTP) {
		fmt.Println("Got a 404 — resource not found")
	}

	// errors.As extracts the concrete *HTTPError so we can read its full data.
	var httpErr *HTTPError
	if errors.As(err, &httpErr) {
		fmt.Printf("  Status: %d | Message: %s\n", httpErr.StatusCode, httpErr.Status)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// CONCEPT 10: Panic and Recover
// ─────────────────────────────────────────────────────────────────────────────
// panic stops normal execution and unwinds the stack. recover, called inside a
// deferred function, halts the unwind and returns the panic value. Use panic
// only for truly unrecoverable programmer errors; prefer returning errors for
// expected failure paths.

// riskyOperation performs integer division. It panics when n == 0 rather than
// returning an error — intentionally showing a panic-worthy programmer mistake.
// In real code, division-by-zero should be caught earlier and returned as an error.
func riskyOperation(n int) {
	if n == 0 {
		// panic accepts any value; here a string describes the violation.
		// The runtime will unwind the stack, running all deferred functions.
		panic("riskyOperation: n must not be zero")
	}
	fmt.Println("riskyOperation result:", 100/n)
}

// safeCall wraps riskyOperation so that any panic is caught and converted into
// a normal error return. The named return value `err` is crucial: the deferred
// closure can assign to it after recover(), and the caller receives that value.
func safeCall(n int) (err error) {
	// The deferred anonymous function runs when safeCall returns — or when the
	// stack unwinds due to a panic — making it the right place for recover().
	defer func() {
		if r := recover(); r != nil {
			// r holds the value passed to panic (a string in this case).
			// We assign to the named return `err`, turning the panic into an error.
			err = fmt.Errorf("recovered panic: %v", r)
		}
	}()
	riskyOperation(n) // may panic
	return nil        // reached only when no panic occurred
}

func panicAndRecover() {
	fmt.Println("\n── Concept 10: Panic and Recover ──")

	// n=0 triggers the panic inside riskyOperation; safeCall catches it.
	if err := safeCall(0); err != nil {
		fmt.Println("Caught via recover:", err)
	}

	// n=5 is valid — no panic, err is nil, safeCall returns normally.
	if err := safeCall(5); err == nil {
		fmt.Println("safeCall(5) succeeded")
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// CONCEPT 11: Error Handling in Goroutines via channels
// ─────────────────────────────────────────────────────────────────────────────
// Goroutines cannot return values to their callers, so errors must be sent
// back through a channel. A common pattern is an (result, error) struct or
// a dedicated error channel.

type result struct {
	value int
	err   error
}

// compute squares n and sends the outcome on ch.
// Negative inputs are treated as errors; valid inputs produce a squared value.
// ch is a send-only channel (chan<-) — the function can only write, not read.
func compute(n int, ch chan<- result) {
	if n < 0 {
		// Send an error result; value will be the zero value (0).
		ch <- result{err: fmt.Errorf("compute: negative input %d", n)}
		return
	}
	// Send a success result; err will be the zero value (nil).
	ch <- result{value: n * n}
}

func goroutineErrors() {
	fmt.Println("\n── Concept 11: Error Handling in Goroutines ──")

	// Buffered channel with capacity 3 — goroutines never block on send
	// because we know exactly how many results to expect.
	ch := make(chan result, 3)

	// Launch three goroutines concurrently; each sends exactly one result.
	go compute(4, ch)  // valid   → sends result{value: 16}
	go compute(-2, ch) // invalid → sends result{err: ...}
	go compute(7, ch)  // valid   → sends result{value: 49}

	// Receive all three results. Order is non-deterministic because goroutines
	// run concurrently, but we always get exactly 3 messages.
	for i := 0; i < 3; i++ {
		r := <-ch
		if r.err != nil {
			fmt.Println("Goroutine error:", r.err)
		} else {
			fmt.Println("Goroutine result:", r.value)
		}
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// CONCEPT 12: Layered / Domain Error Hierarchy
// ─────────────────────────────────────────────────────────────────────────────
// For larger applications, define a hierarchy of error types so different
// layers (repository, service, HTTP handler) can each add context while
// callers can still inspect the root cause through the chain.

// Repository layer
type DBError struct {
	Op  string
	Err error
}

// Error satisfies the error interface, combining the operation name and cause.
func (e *DBError) Error() string { return fmt.Sprintf("db [%s]: %v", e.Op, e.Err) }

// Unwrap exposes the inner error so errors.Is / errors.As can keep traversing
// past DBError to find the root sentinel (e.g. ErrDuplicate).
func (e *DBError) Unwrap() error { return e.Err }

// Service layer
type ServiceError struct {
	Service string
	Err     error
}

// Error satisfies the error interface, labelling the error with the service name.
func (e *ServiceError) Error() string {
	return fmt.Sprintf("service [%s]: %v", e.Service, e.Err)
}

// Unwrap exposes the inner error so the chain can be traversed all the way
// from ServiceError → DBError → ErrDuplicate.
func (e *ServiceError) Unwrap() error { return e.Err }

var ErrDuplicate = errors.New("duplicate entry")

// dbInsert simulates a SQL INSERT that hits a unique-constraint violation.
// It wraps ErrDuplicate inside a DBError so callers get both the operation
// context and the ability to identify the root sentinel.
func dbInsert(email string) error {
	// In a real app this would execute SQL and inspect the driver error.
	return &DBError{Op: "INSERT", Err: ErrDuplicate}
}

// registerUser is the service-layer entry point. It calls dbInsert and, on
// failure, wraps the DB error in a ServiceError to add its own context layer.
func registerUser(email string) error {
	if err := dbInsert(email); err != nil {
		// Wrap the DBError in a ServiceError — callers see the full context.
		return &ServiceError{Service: "UserService", Err: err}
	}
	return nil
}

func layeredErrors() {
	fmt.Println("\n── Concept 12: Layered Error Hierarchy ──")

	err := registerUser("alice@example.com")
	if err != nil {
		// err.Error() prints: "service [UserService]: db [INSERT]: duplicate entry"
		fmt.Println("Error:", err)

		// errors.Is calls Unwrap() on ServiceError → DBError → finds ErrDuplicate.
		if errors.Is(err, ErrDuplicate) {
			fmt.Println("  Root cause: duplicate entry — ask user to log in instead")
		}

		// errors.As walks until it finds a *DBError and assigns it to dbErr,
		// giving access to the Op field without knowing the full chain depth.
		var dbErr *DBError
		if errors.As(err, &dbErr) {
			fmt.Printf("  DB operation that failed: %s\n", dbErr.Op)
		}
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// MAIN — run all demonstrations
// ─────────────────────────────────────────────────────────────────────────────

func main() {
	basicError()       // 1. errors.New
	formattedError()   // 2. fmt.Errorf
	sentinelErrors()   // 3. Sentinel errors + errors.Is
	customErrorTypes() // 4. Custom error types + errors.As
	errorWrapping()    // 5. %w wrapping and Unwrap
	errorsIs()         // 6. errors.Is through a chain
	errorsAs()         // 7. errors.As through a chain
	errorsJoin()       // 8. errors.Join (Go 1.20+)
	customIsAs()       // 9. Custom Is / As methods
	panicAndRecover()  // 10. panic + recover
	goroutineErrors()  // 11. Errors in goroutines
	layeredErrors()    // 12. Layered domain error hierarchy
}
