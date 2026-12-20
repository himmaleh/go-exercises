package main

import "fmt"

func main() {
	var stock map[string]int // default value is nil
	var drink string         // default value is ""

	fmt.Println(stock) // prints empty map
	fmt.Println("location in memory", &stock)
	fmt.Printf("location in memory %p\n", &stock)
	fmt.Println(drink) // prints nothing

	if stock == nil {
		fmt.Printf("stock map is nil!")
	}

	// stock["expresso"] = 10
	// stock["latte"] = 25
	// fmt.Println("products in stock:", stock) // nil map throws an error "panic: assignment to entry in nil map"

}
