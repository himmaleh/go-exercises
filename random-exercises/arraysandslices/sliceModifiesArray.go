package main

import "fmt"

func main() {

	brushTypes := [...]string{"Round", "Wash", "Quill", "Liner", "Hake", "Bamboo"}
	cart := brushTypes[:3]

	fmt.Println("before slice change: ")
	fmt.Println("brush types:", brushTypes)
	fmt.Println("brushes in cart:", cart)

	cart[0] = "Flat" // changing an element in the slice changes that element in array as well
	fmt.Println("after modifying cart:")
	fmt.Println("types of brushes:", brushTypes)
	fmt.Println("brushes in cart:", cart)

}
