package main

import (
	"fmt"
	"time"
)

// Enumerated types
type OrderStatus string

const (
	Received  OrderStatus = "received"
	Confirmed OrderStatus = "confirmed"
	Prepared  OrderStatus = "prepared"
	Delivered OrderStatus = "delivered"
)

func changeOrderStatus(status OrderStatus) {
	fmt.Println("Changing order status to =>", status, ", at Time =", time.Now())
}

func main() {
	changeOrderStatus(Received)
	changeOrderStatus(Confirmed)
	changeOrderStatus(Prepared)
	changeOrderStatus(Delivered)
}
