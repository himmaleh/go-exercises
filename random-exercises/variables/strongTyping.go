package main

import (
	"fmt"
)

func main() {
	// var total float32
	price := 4.50  // price of one cup of coffee
	quantity := 15 // number of coffee cups sold
	// total := price * quantity // go doesn't convert types automatically

	total := price * float64(quantity)

	fmt.Printf("\n Total amount: %.2f", total)

}
