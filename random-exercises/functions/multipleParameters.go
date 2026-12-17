package main

import (
	"fmt"
)

func getBookInfo(authorName string, title string, year int) {

	fmt.Printf("%s was written by %s in the year %d.\n", title, authorName, year)
}

func main() {

	getBookInfo("Bukowski", "Post Office", 1971)
	getBookInfo("Hemingway", "Old man and the Sea", 1952)

}
