package main

import (
	"fmt"
	"math/rand"
	"time"
)

/*
Channels are a powerful concurrency primitive in Go that allow goroutines to communicate and
synchronize with each other.
A channel is a typed conduit through which you can send and receive values with the channel operator, `<-`.
It acts as a pipe that connects concurrent goroutines, allowing them to exchange data safely
without explicit locks or shared memory.

CHANNEL_NAME <- 'Some Value' means "send 'Some Value' into CHANNEL_NAME"
'Some Variable' := <-CHANNEL_NAME means "receive a value from CHANNEL_NAME in Some Variable"
*/

// ─── CONCEPT 1: Basic Unbuffered Channel ────────────────────────────────────
// An unbuffered channel blocks the sender until the receiver is ready,
// and blocks the receiver until the sender sends. Both sides must be ready.
func basicChannel() {
	fmt.Println("\n── Concept 1: Basic Unbuffered Channel ──")
	messageChan := make(chan string)

	// sender must run in a goroutine, otherwise it blocks forever (deadlock)
	go func() {
		messageChan <- "ping"
	}()

	msg := <-messageChan // blocks until goroutine sends
	fmt.Println("Received:", msg)
}

// ─── CONCEPT 2: Channel as a Return Mechanism ───────────────────────────────
// Instead of returning a value directly, a goroutine sends the result
// into a channel. The caller receives it when ready (acts like a future/promise).
func sum(result chan int, num1 int, num2 int) {
	numResult := num1 + num2
	result <- numResult // send result into channel
}

func channelAsReturn() {
	fmt.Println("\n── Concept 2: Channel as Return Mechanism ──")
	result := make(chan int)

	go sum(result, 4, 5)

	res := <-result // blocking: waits until sum() sends
	fmt.Println("Sum result:", res)
}

// ─── CONCEPT 3: Goroutine Synchronizer (Done Channel) ───────────────────────
// A bool channel is used as a signal to wait for a goroutine to finish.
// This is the simplest form of goroutine synchronization without WaitGroups.
func task(done chan bool) {
	defer func() { done <- true }() // signal completion when function exits

	fmt.Println("Task: processing work...")
	time.Sleep(500 * time.Millisecond)
}

func goroutineSynchronizer() {
	fmt.Println("\n── Concept 3: Goroutine Synchronizer (Done Channel) ──")
	done := make(chan bool)

	go task(done)

	<-done // block main goroutine until task() signals done
	fmt.Println("Task: finished, main continues")
}

// ─── CONCEPT 4: Buffered Channel ────────────────────────────────────────────
// A buffered channel allows sending up to N values without a receiver ready.
// Sender only blocks when the buffer is full; receiver only blocks when empty.
func bufferedChannel() {
	fmt.Println("\n── Concept 4: Buffered Channel ──")
	messageChan := make(chan string, 2) // buffer size = 2

	// no goroutine needed — sends don't block because buffer has space
	messageChan <- "1@example.com"
	messageChan <- "2@example.com"

	fmt.Println("Buffered receive 1:", <-messageChan)
	fmt.Println("Buffered receive 2:", <-messageChan)
}

// ─── CONCEPT 5: Range Over Channel ──────────────────────────────────────────
// `for range` on a channel receives values until the channel is closed.
// Closing the channel is mandatory, otherwise the loop blocks forever.
func processNum(numChan chan int) {
	for num := range numChan { // exits loop when channel is closed
		fmt.Println("Processing number:", num)
		time.Sleep(300 * time.Millisecond)
	}
	fmt.Println("processNum: channel closed, done")
}

func rangeOverChannel() {
	fmt.Println("\n── Concept 5: Range Over Channel ──")
	numChan := make(chan int)

	go processNum(numChan)

	for i := 0; i < 5; i++ {
		numChan <- rand.Intn(100)
	}

	close(numChan) // must close so the range loop in processNum exits
	time.Sleep(1500 * time.Millisecond)
}

// ─── CONCEPT 6: Directional Channels (Send-Only / Receive-Only) ─────────────
// Channel direction is enforced at compile time:
//
//	chan<- T  →  send-only
//	<-chan T  →  receive-only
//
// This prevents unintended reads/writes and documents intent clearly.
func emailSender(emailChan <-chan string, done chan<- bool) { // receive-only, send-only
	defer func() { done <- true }() // done chan is send-only, we can only send into it

	for email := range emailChan { // emailChan is receive-only, we can only receive from it
		fmt.Println("Sending email to:", email)
		time.Sleep(200 * time.Millisecond)
	}
}

func directionalChannels() {
	fmt.Println("\n── Concept 6: Directional Channels ──")
	emailChan := make(chan string, 100) // large buffer so all sends are non-blocking
	done := make(chan bool)

	go emailSender(emailChan, done)

	for i := 1; i <= 5; i++ {
		emailChan <- fmt.Sprintf("%d@gmail.com", i)
	}
	fmt.Println("All emails queued.")

	close(emailChan) // signal emailSender to stop ranging
	<-done           // wait for emailSender to finish
}

// ─── CONCEPT 7: Select Statement (Multiplexing Channels) ────────────────────
// `select` waits on multiple channel operations simultaneously.
// It picks whichever case is ready first (randomly if multiple are ready).
// Used for timeouts, fan-in patterns, and non-blocking receives.
func selectStatement() {
	fmt.Println("\n── Concept 7: Select Statement ──")
	chan1 := make(chan int)
	chan2 := make(chan string)

	go func() { chan1 <- 10 }()
	go func() { chan2 <- "pong" }()

	for i := 0; i < 2; i++ {
		select {
		case val := <-chan1:
			fmt.Println("Received from chan1 (int):", val)
		case val := <-chan2:
			fmt.Println("Received from chan2 (string):", val)
		}
	}
}

// ─── main ────────────────────────────────────────────────────────────────────
func main() {
	basicChannel()          // 1. unbuffered channel
	channelAsReturn()       // 2. channel as return mechanism
	goroutineSynchronizer() // 3. done channel synchronization
	bufferedChannel()       // 4. buffered channel
	rangeOverChannel()      // 5. range over channel + close
	directionalChannels()   // 6. send-only / receive-only channels
	selectStatement()       // 7. select multiplexing
}
