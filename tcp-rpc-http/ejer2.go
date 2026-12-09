package main

import "fmt"

func main() {
	price := 1500.00
	amount := 3
	discount := 0.10
	subtotal := price * float64(amount)
	discount_total := subtotal * discount
	total := subtotal - discount_total
	fmt.Printf("the total price after the descount is: %.2f\n", total)
}
