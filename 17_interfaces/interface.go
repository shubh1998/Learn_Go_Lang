package main

import "fmt"

/**
 * Interface -
	  - An interface is a collection of method signatures that defines a contract for types that implement it.
	  - It specifies a set of behaviors that a type must implement, without providing any implementation details.
*/

type paymenter interface {
	pay(amount float32)
	refund(amount float32, account string)
}

type payment struct {
	gateway paymenter
}

/*
  - Open close principle =>
    it is part of SOLID principles which states that software entities
    (classes, modules, functions, etc.) should be open for extension but closed for modification.
    This means that we should be able to add new functionality to a software entity without changing
    its existing code. In the above code, we have defined a payment struct which has a gateway field
    of type paymenter interface. This allows us to add new payment gateways without changing the
    existing code of the payment struct. We can simply implement the paymenter interface for the new
    gateway and use it in the payment struct. This way we can extend the functionality of the payment
    struct without modifying its existing code.
*/
func (p payment) makePayment(amount float32) {
	// razorpayPaymentGw := razorpay{}
	// stripePaymentGw := stripe{}
	// razorpayPaymentGw.pay(amount)
	p.gateway.pay(amount)
}

// Implementing the paymenter interface for different payment gateways
// 1. Razorpay payment gateway implementation
type razorpay struct{}

func (r razorpay) pay(amount float32) {
	// logic to make payment
	fmt.Printf("Making %.2f ₹ a payment using razorpay .... \n", amount)
}

// 2. fakePayment payment gateway implementation for testing
type fakepayment struct{}

func (f fakepayment) pay(amount float32) {
	fmt.Printf("Making %.2f ₹ a payment using fakepayment .... \n", amount)
}

func (f fakepayment) refund(amount float32, account string) {
	fmt.Printf("Refunding %f ₹ to account %s using fakepayment .... \n", amount, account)
}

// 3. paypal payment gateway implementation for testing
type paypal struct{}

func (p paypal) pay(amount float32) {
	fmt.Printf("Making %.2f ₹ a payment using paypal .... \n", amount)
}

func (p paypal) refund(amount float32, account string) {
	fmt.Printf("Refunding %f ₹ to account %s using paypal .... \n", amount, account)
}

func main() {
	paypalGw := paypal{}
	newPayment1 := payment{
		gateway: paypalGw,
	}
	newPayment1.makePayment(100)
	newPayment1.gateway.refund(50, "user_account_123")

	// razorpayGw := razorpay{}
	// newPayment2 := payment{
	// 	// RazorPay will not as it don't have refund functionality and in paymenter we define
	// 	// that methods as mandatory one so that razorPay will not work.
	// 	gateway: razorpayGw,
	// }
	// newPayment2.makePayment(200)

	fakePaymentGw := fakepayment{}
	newPayment3 := payment{
		gateway: fakePaymentGw,
	}
	newPayment3.makePayment(300)
	newPayment3.gateway.refund(150, "user_account_456")
}
