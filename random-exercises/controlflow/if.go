package main

import "fmt"

func main() {
	orderTotal := 15.0
	minimumTotalRequired := 12.0
	if orderTotal > minimumTotalRequired {
		fmt.Println("You get a free cookie with your order!")
	}

	orderTotal = 7.50
	if orderTotal > minimumTotalRequired {
		fmt.Println("You need to spend more to get a free cookie!")
	}
}
