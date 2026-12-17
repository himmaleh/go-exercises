package main

import (
	"fmt"
)

func calculatePriceAfterDiscount(price float64, discountRate float64) float64 {

	fmt.Println("Memory location of the variable price:", &price)
	// newPrice := price - (price * discountRate)
	// return newPrice
	return price - (price * discountRate)

}

func main() {

	coffeePrice := 7.0
	discount := 0.10
	fmt.Printf("Basic coffee price: $%.2f\n", coffeePrice)

	coffeePrice = calculatePriceAfterDiscount(coffeePrice, discount)
	fmt.Printf("Price without discount: $%.2f\n", coffeePrice)
	fmt.Printf("Memory location of the variable price: %p\n", &coffeePrice)
}
