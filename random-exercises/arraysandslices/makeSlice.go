package main

import "fmt"

func main() {
	ratings := []int{7, 2, 8, 9, 6}
	fmt.Println("before update", ratings)

	ratings[2] = 3
	fmt.Println("after update", ratings)
	fmt.Println("length of this slice is", len(ratings))

	brushTypes := make([]string, 3)
	fmt.Println("brush types: ", brushTypes)

	brushTypes[0] = "Round"
	brushTypes[1] = "Quill"
	brushTypes[2] = "Mop"

	fmt.Println("types of brushes: ", brushTypes)

}
