package main

import "fmt"

func main() {
	dailyIncome := []float64{120.50, 98.25, 67.8, 583.1, 38.1, 558.9, 77.4, 588.2, 71554.2, 211.3, 72.1, .2}
	months := []string{"January", "Feburary", "March", "April", "May", "June", "July", "August", "September", "October", "Novenber", "December"}

	fmt.Println("Monthly Income Report:")

	var totalIncome float64

	for i, income := range dailyIncome {

		month := months[i]
		fmt.Printf("%d. income for the month of %s is:$%.2f \n", i, month, income)
		totalIncome += income
	}
	fmt.Println("-----------------------------------------------")
	fmt.Println("total income for the entire year is: $", totalIncome)

}
