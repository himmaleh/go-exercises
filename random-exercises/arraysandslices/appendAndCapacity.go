package main

import "fmt"

func main() {

	brushTypes := []string{"hake", "rigger", "cats tongue"}
	fmt.Println("types of brushes:", brushTypes)
	fmt.Println("length:", len(brushTypes), "capacity:", cap(brushTypes))
	fmt.Printf("Memory location: %p \n", &brushTypes)
	fmt.Printf("memory location of \"hake\": %p \n", &brushTypes[0])
	fmt.Println("-------------------------")

	brushTypes = append(brushTypes, "liner")
	fmt.Println("cart after adding another brush", brushTypes)
	fmt.Println("length:", len(brushTypes), "capacity:", cap(brushTypes))
	fmt.Printf("Memory location: %p \n", &brushTypes)
	fmt.Printf("memory location of \"hake\": %p \n", &brushTypes[0])
	fmt.Println("-------------------------")

	brushTypes = append(brushTypes, "mop")
	fmt.Println("cart after adding another brush", brushTypes)
	fmt.Println("length:", len(brushTypes), "capacity:", cap(brushTypes))
	fmt.Printf("Memory location: %p \n", &brushTypes)
	fmt.Printf("memory location of \"hake\": %p \n", &brushTypes[0])
	fmt.Println("-------------------------")

	brushSizes := make([]string, 0, 5)
	fmt.Println("Len of brushSizes", len(brushSizes), "capacity of brushSizes:", cap(brushSizes))
	fmt.Println("-------------------------")

	// runtime error when adding value to len 0 array, use append to add elements
	brushSizes = append(brushSizes, "small")
	fmt.Println("length of brushsizes after append", len(brushSizes), "capacity of brushSizes after append", cap(brushSizes))
}
