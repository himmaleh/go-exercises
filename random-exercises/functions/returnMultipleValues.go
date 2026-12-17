package main

import "fmt"

func processPayment(orderTotal float64, tax float64, amountPaid float64) (float64, float64, string) {

	totalAmountDue := orderTotal + tax
	change := amountPaid - totalAmountDue
	return totalAmountDue, change, "Thanks!"

}

func main() {

	totalCost, change, message := processPayment(60, 5, 100)
	fmt.Printf("Total cost with tax: $%.2f\nChange of $%.2f will be returned to you. %s\n", totalCost, change, message)

}
