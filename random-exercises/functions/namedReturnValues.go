package main

import (
	"fmt"
)

func estimateReadTime(numberOfPages int, pagePerHour int, titleofTheBook string) (totalTimeHours int, bookTitle string) {
	totalTimeHours = numberOfPages / pagePerHour
	bookTitle = titleofTheBook
	return // naked return
}

func main() {

	readTime, title := estimateReadTime(1099, 25, "Ducks,Newburyport")
	fmt.Printf("Estimated read time for %s is about %d hours.", title, readTime)

}
