package main

import "fmt"

func main() {
	var coffeePrice = 4.50
	fmt.Println("Coffee price", coffeePrice)

	fmt.Println("Memory address of price 4.50", &coffeePrice)
	coffeePrice = 5.00
	fmt.Println("Memory address of price 5.00", &coffeePrice)

	// pointerToCoffeePrice := &coffeePrice // same as next line
	var pointerToCoffeePrice *float64 = &coffeePrice
	*pointerToCoffeePrice = 7.50
	/* go to the memory location where pointerToCoffeePrice points to
	and change value in this location */

	fmt.Println("Updated coffeePrice:", coffeePrice)

}
