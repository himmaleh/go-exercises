package main

import "fmt"

func main() {

	fmt.Println("Welcome to internet archive!")

	for {
		var bookName string
		fmt.Print("Enter name of the book you want to read (or type 'exit' to quit): ")
		fmt.Scanln(&bookName)
		fmt.Printf("\nAre you looking for %s? \n", bookName)
		if bookName == "exit" {
			fmt.Println("Thank you for visiting internet archive! Visit again ^.^")
			break
		}
		fmt.Printf("You can read %s online in our digital library \n", bookName)
		// var reply string
		// fmt.Println("if this is the book you're looking for type yes")
		// fmt.Scanln(&reply)
		// if reply == "yes" {
		// 	fmt.Printf("You can read %s online in our digital library \n", bookName)
		// } else {
		// 	fmt.Println("Sorry! we dont have the book you're looking for \n")
		// }

	}

}
