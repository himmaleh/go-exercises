package main

import "fmt"

func main() {

	var bookTitles [4]string // default element type
	fmt.Println(bookTitles)

	bookTitles = [4]string{"The Death of Ivan Ilyich", "Resurrection", "The Kreutzer Sonata"}
	bookTitles[3] = "War and Peace"
	fmt.Println("Fourth element of this array is:", bookTitles[3])
	fmt.Println("length of this array is:", len(bookTitles))
	fmt.Println("all elements in this array:", bookTitles)

}
