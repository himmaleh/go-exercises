package main

import "fmt"

func main() {

	readTime := 6
	isMember := true
	amountSpentOnBooks := 158.50

	// option 1
	if (readTime >= 2) && (readTime >= 5) && isMember && (amountSpentOnBooks > 100.0) {
		fmt.Println("Member is eligible for 2 free books!")
	} else {
		fmt.Println("Spend more time reading books to get free books!")
	}

	// OPTION 2 (not recommended)
	// 	if readTime >= 3 {
	// 		if readTime >= 5 {
	// 			if isMember {
	// 				if amountSpentOnBooks >= 150.0 {
	// 					fmt.Println("Member is eligible for 2 free books!")
	// 				}

	// 			}
	// 		}
	// 	} else {
	// 		fmt.Println("Spend more time reading books to get free books!")
	// 	}

}
