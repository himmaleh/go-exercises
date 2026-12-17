package main

import "fmt"

func applyDiscount(price *float64, discountRate float64) {
	//fmt.Println("Memory location of the price in calculatePriceAfterDiscount fn:", &price)
	*price = *price - (*price * discountRate)

}

func main() {
	var coffeePrice float64 = 7.00
	// fmt.Println("Memory location of coffeePrice in main fn:", &coffeePrice)
	var discount float64 = 0.10
	fmt.Printf("Basic coffee price: $%.2f\n", coffeePrice)

	applyDiscount(&coffeePrice, discount)
	fmt.Printf("Price with discount: $%.2f\n", coffeePrice)

}
