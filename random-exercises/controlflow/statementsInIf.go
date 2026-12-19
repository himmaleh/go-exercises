package main

import "fmt"

func getOrderWithTax(amount float64, tax float64) float64 {
	return amount + amount*tax
}

func main() {
	if readTime := 15; readTime > 10 {
		fmt.Println("You are eligible for 2 free books!")
	}

	if fullAmount := getOrderWithTax(12.20, 3.02); fullAmount > 15 {
		fmt.Println("You can join coffee club")
	}

	fmt.Println("*_*_*_*_*_*_*_*_*_*_*_*_*_*")
	totalLoyaltyPoints := 142

	if totalLoyaltyPoints++; totalLoyaltyPoints > 120 {
		fmt.Println("Total loyalty points: ", totalLoyaltyPoints)
		fmt.Println("you can become gold member")

	}
}
