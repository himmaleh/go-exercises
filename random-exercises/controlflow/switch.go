package main

import "fmt"

func main() {

	author := "shaw"

	switch author {
	case "tolstoy":
		fmt.Println("I am currently reading short stories by Tolstoy!")
	case "shakespeare":
		fmt.Println("I am currently reading short stories by Shakespeare!")
	case "shaw":
		fmt.Println("I am currently reading plays by G.B. Shaw!")
	case "huxley":
		fmt.Println("I am currently reading short stories by Huxley!")
	default:
		fmt.Println("I have a headache!")
	}

	// use switch instead
	// if day == "Monday" || day == "Wednesday" {
	// 	fmt.Println("Weekday special: Buy one get one 50% off")
	// } else if day == "Saturday" || day == "Friday" {
	// 	fmt.Println("Weekend special: Free croissant with any coffee!")
	// } else {
	// 	fmt.Println("Unknown day?!?!")
	// }

}
