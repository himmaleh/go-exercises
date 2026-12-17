package main

import "fmt"

func main() {
	var coffeeSizes = [...]string{"small", "medium", "large", "extralarge"}
	var priceofCoffee = [...]int{50, 80, 100, 120}

	fmt.Println("Price of", coffeeSizes[0], "coffee is:", priceofCoffee[0])

}
