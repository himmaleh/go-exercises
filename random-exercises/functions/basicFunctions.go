package main

import (
	"fmt"
)

func greet(greetMessage string, coffeeShopName string) {
	//var greetMessage =
	fmt.Println(greetMessage, coffeeShopName)
}

func main() {

	// ("Welcome to the coffee shop", "Brew & Beans")
	greet("Welcome to the Coffee Shop", "'Brew&Beans'")
	greet("Welcome to the Coffee Shop", "Coffee&Milk")

}
