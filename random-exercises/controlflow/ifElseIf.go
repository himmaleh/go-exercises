package main

import "fmt"

func main() {

	var points int // default value for int is zero

	if points > 0 {
		fmt.Println("Client earned some points")
	}

	points = 75
	if points >= 100 {
		fmt.Println("platinum member: free coffee every day!")
	} else if points >= 50 {
		fmt.Println("gold member: free coffee every other day!")
	} else if points >= 25 {
		fmt.Println("silver member: free coffee on weekends!")
	} else {
		fmt.Println("bronze member: free coffee on sunday!")
	}

}
