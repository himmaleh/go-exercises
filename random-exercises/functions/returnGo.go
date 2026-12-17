package main

import "fmt"

func bookstoreLoyaltyPoints(amountSpent float64, numberofBooks int) int {
	// calculate loyalty points by each customer by calculating the amount spent by them on books
	loyaltyPoints := int(amountSpent * float64(numberofBooks))
	return loyaltyPoints
}

func main() {

	var newlyEarnedPoints int = bookstoreLoyaltyPoints(55.76, 8)
	fmt.Printf("Total points earned today:%d", newlyEarnedPoints)

}
