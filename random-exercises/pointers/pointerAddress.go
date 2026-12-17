package main

import "fmt"

func main() {

	coffee := "Espresso"
	pointer := &coffee

	fmt.Println("coffee name for coffee variable:", coffee)
	fmt.Println("Memory location:", pointer)
	fmt.Printf("Pointer address: %p \n", pointer)

	fmt.Println("---------------------------")
	coffeeCopy := coffee

	fmt.Println("Coffee name for coffeeCopy: ", coffeeCopy)
	fmt.Println("Memory location:", &coffeeCopy)
	fmt.Printf("Pointer address: %p\n", &coffeeCopy)

}
