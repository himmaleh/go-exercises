package main

import "fmt"

func main() {

	bookTitles := [...]string{"The Death of Ivan Ilyich", "Resurrection", "The Kreutzer Sonata", "War and Peace"}
	fmt.Println("Book Titles:", bookTitles)

	slice := bookTitles[2:4] // same type as array
	fmt.Println("Slice of the booktitle array:", slice)

}
