package main

import "fmt"

func main() {

	var coffeeName = "Espresso"
	var size = "Small"
	price := 2.50

	fmt.Println(size, coffeeName, "price is $", price)
	fmt.Printf("%s %s price is $%f\n \n", size, coffeeName, price)

	// zero values for variables

	var totalOrderQty int
	var customerName string
	var productAvailablility bool

	fmt.Printf("TotalQuantityofOrders: %d \n CustomerName: %s\n Is product available: %v", totalOrderQty, customerName, productAvailablility)

}
