package main

import (
	"fmt"
)

func main() {

	const rewardPoints = 46                                          // untyped constant with integer value
	fmt.Printf("Default type of rewardPoints is %T\n", rewardPoints) // int
	var totalRewardPoints float64 = 590.96778

	totalRewardPoints += rewardPoints // adding untyped constant to a float64 - valid, constant adapts
	fmt.Printf("Updated loyalty points %.3f", totalRewardPoints)

}
