package main

import "fmt"

func main() {
	customerName := "Yelena"
	orderedSize := "Large"

	if orderedSize == "small" {
		fmt.Println(customerName, "ordered a Small coffee.")
	} else {
		fmt.Println(customerName, "ordered a Large coffee.")
	}

}
