package main

import (
	"fmt"
)

func main() {
	var coffeeType string = "Latte"
	//var quantity int = 2
	var unitPrice float64 = 4.25

	var (
		customerName string = "sfdgERgg"
		TableNum     int    = 9
		// isReadyToPay bool   = flase
	)
	const (
		SizeSmall  = "S"
		SizeMedium = "M"
		SizeLarge  = "L"
	)
	fmt.Println("MR.", customerName, "ordered a Medium /", SizeMedium, coffeeType, "which is priced at $", unitPrice, "please serve it at table number:", TableNum, "Thank you! ^.^")

}
