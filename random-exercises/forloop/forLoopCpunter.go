package main

import "fmt"

func main() {

	readHours := 10
	for i := 1; i <= readHours; i += 3 {
		fmt.Printf("Studying for %d hours.\n", i)
	}

	fmt.Println("-----------------------")

	for i := readHours; i >= 1; i -= 3 {
		fmt.Printf("Studying for %d hours.\n", i)

	}

}
