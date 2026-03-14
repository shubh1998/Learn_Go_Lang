package main

import (
	"fmt"
	"time"
)

// customer struct
type customer struct {
	name  string
	phone string
}

// order struct with embedded customer struct
type order struct {
	id        string
	amount    float32
	status    string
	createdAt time.Time // nanosecond precision
	customer
}

// Function attached to STRUCT "ORDER" to create a new order
func createNewOrder(id string, amount float32, status string) *order {
	// initial setup goes here...
	myOrder := order{
		id:        id,
		amount:    amount,
		status:    status,
		createdAt: time.Now(),
	}
	return &myOrder
}

// Receiver function to change the status of an order
func (o *order) changeStatus(status string) {
	o.status = status
}

// Receiver function to get the amount of an order
func (o order) getAmount() float32 {
	return o.amount
}

func basicStruct() {
	newCustomer := customer{
		name:  "john",
		phone: "1234567890",
	}

	fmt.Println("New Customer ===>", newCustomer)
}

func AnonymousStruct() {
	// Anonymous STRUCT without a name, we can use it directly without creating a new type
	language := struct {
		name   string
		isGood bool
	}{"golang", true}
	fmt.Println("Anonymous language struct ===>", language)
}

func EmbeddedStruct() {
	newOrder := order{
		id:     "1",
		amount: 30,
		status: "received",
		customer: customer{
			name:  "john",
			phone: "1234567890",
		},
	}

	newOrder.createdAt = time.Now()
	newOrder.customer.name = "robin"
	fmt.Println("Updated New Order with Embedded customer info ===>", newOrder)

	// Using function attached with struct to create a new order
	myOrder := createNewOrder("1", 30.50, "received")
	fmt.Println("My order =====", myOrder)
	// Using receiver function to change the status of an order
	myOrder.changeStatus("confirmed")
	fmt.Println("Updated My Order Status  ===>", myOrder.status)

	// if you don't set any field in struct, by default the values will be zeroed values (for int => 0, float => 0, string "", bool => false)
	myNewOrder := order{
		id:     "1",
		amount: 50.00,
		status: "received",
	}
	fmt.Println("My new order with zeroed values ===>", myNewOrder)
	myNewOrder.changeStatus("confirmed")
	myNewOrder.createdAt = time.Now()
	fmt.Println("My New Order updated one ===>", myNewOrder.status)
}

func main() {
	basicStruct()
	AnonymousStruct()
	EmbeddedStruct()
}
