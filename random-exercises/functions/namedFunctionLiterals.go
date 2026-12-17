package main

import (
	"fmt"
)

func main() {
	readingSpeedHours := 25

	readTime := func(numberOfPages int) (estimatedTime int) {
		return numberOfPages / readingSpeedHours
	}

	estimatedReadingTime := readTime(1466)
	fmt.Printf("Estimated reading time for that book is %d hours.", estimatedReadingTime)

}
